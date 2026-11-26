import { reactive, ref, computed } from 'vue'
import { GetBrewData, GetBrewCasks, GetBrewFormulae, GetBrewTaps, StartService, StopService, GetAppIcons, RestartService, AddTap, RemoveTap, UpdateTap, UpdateAllTaps, SearchPackages, InstallPackage, GetDockerContainers, DetectAbnormalPackages, UninstallPackage, Autoremove, GetPackageDependencies } from '../../wailsjs/go/main/App'

// 自动刷新间隔（2分钟）
const AUTO_REFRESH_INTERVAL = 120000

export function useBrew() {
  const data = reactive({ formulae: [], casks: [], taps: [], loading: false })
  const currentTab = ref('overview') // 当前 tab
  const searchQuery = ref('')
  const processingMap = reactive(new Map())
  const toast = reactive({ show: false, msg: '', type: 'success' })
  const dockerCount = ref(0) // Docker 容器数量

  // 异常包检测结果
  const abnormalMap = reactive(new Map()) // name -> AbnormalInfo

  // 确认弹窗状态
  const confirmDialog = reactive({
    show: false,
    title: '',
    message: '',
    extra: '',
    type: 'danger',
    showCheckbox: false,
    checkboxLabel: '',
    confirmText: '确认',
    cancelText: '取消',
    resolve: null,
    confirmDisabled: false,
  })

  // 自动刷新进度条状态
  const refreshProgress = reactive({
    isRefreshing: false,    // 是否正在刷新
    progress: 0,           // 进度百分比 (0-100)
    lastRefreshTime: null   // 上次刷新时间
  })

  let refreshTimer = null
  let iconRequestId = 0

  // 统一的提示函数
  function showToast(msg, type = 'success') {
    toast.msg = msg
    toast.type = type
    toast.show = true
    setTimeout(() => { toast.show = false }, 3000)
  }

  // 设置当前 tab
  function setCurrentTab(tab) {
    currentTab.value = tab
  }

  // 搜索过滤逻辑
  const filteredFormulae = computed(() =>
    data.formulae.filter(item => item.name.toLowerCase().includes(searchQuery.value.toLowerCase()))
  )

  const filteredCasks = computed(() =>
    data.casks.filter(item => item.name.toLowerCase().includes(searchQuery.value.toLowerCase()))
  )

  // 设置 Docker 容器数量（内部复用函数）
  function setDockerCount(result) {
    if (result.success) {
      dockerCount.value = (result.data || []).length
    } else {
      dockerCount.value = 0
    }
  }

  // 全量刷新（启动时用）
  async function updateList() {
    try {
      data.loading = true
      refreshProgress.isRefreshing = true

      const [brewResult, dockerResult] = await Promise.allSettled([
        GetBrewData(),
        GetDockerContainers()
      ])

      if (brewResult.status === 'fulfilled') {
        const res = brewResult.value || {}
        data.casks = (res.casks || []).map(item => ({ ...item, iconBase64: '' }))
        data.formulae = res.formulae || []
        data.taps = res.taps || []
        applyAbnormalFlags()
        hydrateCaskIcons(data.casks)
      } else {
        showToast(`刷新 Homebrew 数据失败: ${brewResult.reason}`, 'error')
      }

      if (dockerResult.status === 'fulfilled') {
        setDockerCount(dockerResult.value)
      } else {
        dockerCount.value = 0
      }

      // 更新刷新时间
      refreshProgress.lastRefreshTime = Date.now()
      refreshProgress.progress = 0
    } catch (err) {
      console.error("刷新失败:", err)
    } finally {
      data.loading = false
      refreshProgress.isRefreshing = false
    }
  }

  // 只刷新当前 tab 的数据
  async function refreshCurrentTab() {
    try {
      refreshProgress.isRefreshing = true

      if (currentTab.value === 'gui') {
        await refreshCasks()
      } else if (currentTab.value === 'tui') {
        await refreshFormulae()
      } else if (currentTab.value === 'taps') {
        await refreshTaps()
      } else if (currentTab.value === 'docker') {
        await updateDockerCount()
      } else {
        // overview 需要全部数据
        await updateList()
      }

      // 刷新后后台重新检测异常，不阻塞 UI
      detectAbnormalPackages()

      // 更新刷新时间
      refreshProgress.lastRefreshTime = Date.now()
      refreshProgress.progress = 0
    } finally {
      refreshProgress.isRefreshing = false
    }
  }

  // 只刷新 casks (GUI 应用) — 按需获取，不再拉取全部数据
  async function refreshCasks() {
    try {
      const casks = await GetBrewCasks()
      data.casks = casks.map(item => ({ ...item, iconBase64: '' }))
      applyAbnormalFlags()
      hydrateCaskIcons(data.casks)
    } catch (err) {
      console.error("刷新 Casks 失败:", err)
    }
  }

  async function hydrateCaskIcons(casks) {
    const names = casks.map(c => c.name)
    if (names.length === 0) return

    const requestId = ++iconRequestId
    try {
      const iconMap = await GetAppIcons(names)
      if (requestId !== iconRequestId) return

      data.casks = data.casks.map(item => ({
        ...item,
        iconBase64: iconMap[item.name] || item.iconBase64 || ''
      }))
    } catch (err) {
      console.error("加载 Cask 图标失败:", err)
    }
  }

  // 只刷新 formulae (命令行工具) — 按需获取，不再拉取全部数据
  async function refreshFormulae() {
    try {
      data.formulae = await GetBrewFormulae()
      applyAbnormalFlags()
    } catch (err) {
      console.error("刷新 Formulae 失败:", err)
    }
  }

  // 只刷新 taps — 直接调用 GetBrewTaps，不再经过 GetBrewData
  async function refreshTaps() {
    try {
      data.taps = await GetBrewTaps() || []
    } catch (err) {
      console.error("刷新 Taps 失败:", err)
    }
  }

  // 启动定时刷新（每 2 分钟刷新当前 tab）
  function startAutoRefresh() {
    if (refreshTimer) return

    // 初始化刷新时间
    refreshProgress.lastRefreshTime = Date.now()

    // 启动进度条更新定时器（每秒更新一次）
    const progressTimer = setInterval(() => {
      if (refreshProgress.lastRefreshTime && !refreshProgress.isRefreshing) {
        const elapsed = Date.now() - refreshProgress.lastRefreshTime
        const progress = Math.min((elapsed / AUTO_REFRESH_INTERVAL) * 100, 100)
        refreshProgress.progress = progress
      }
    }, 1000)

    // 启动自动刷新定时器
    refreshTimer = setInterval(() => {
      refreshCurrentTab()
    }, AUTO_REFRESH_INTERVAL)

    // 将进度条定时器存储到 refreshTimer 对象中以便清理
    refreshTimer.progressTimer = progressTimer
  }

  // 停止定时刷新
  function stopAutoRefresh() {
    if (refreshTimer) {
      // 清除进度条定时器
      if (refreshTimer.progressTimer) {
        clearInterval(refreshTimer.progressTimer)
      }
      clearInterval(refreshTimer)
      refreshTimer = null
    }
    // 重置进度状态
    refreshProgress.progress = 0
    refreshProgress.lastRefreshTime = null
  }

  // 服务启动/停止逻辑
  async function handleService(item) {
    processingMap.set(item.name, true)
    try {
      let result = item.status === 'started' ? await StopService(item.name) : await StartService(item.name)
      if (result.success) {
        showToast(result.message, 'success')
        await refreshCurrentTab() // 操作后刷新当前 tab
      } else {
        showToast(result.message, 'error')
      }
    } catch (err) {
      showToast("系统错误: " + err, 'error')
    } finally {
      processingMap.delete(item.name)
    }
  }

  async function handleRestart(name) {
    if (processingMap.has(name)) return
    processingMap.set(name, true)
    try {
      const result = await RestartService(name)
      showToast(result.success ? result.message : "系统错误: " + result.message, result.success ? 'success' : 'error')
      if (result.success) {
        await refreshCurrentTab()
      }
    } catch (err) {
      showToast("系统异常: " + err, 'error')
    } finally {
      processingMap.delete(name)
    }
  }

  // ======================== 异常检测 ========================

  async function detectAbnormalPackages() {
    try {
      const abnMap = await DetectAbnormalPackages()
      abnormalMap.clear()
      // 同步异常标记到 data 中的包
      data.casks.forEach(c => {
        c.abnormal = !!(abnMap[c.name] && abnMap[c.name].abnormal)
      })
      data.formulae.forEach(f => {
        f.abnormal = !!(abnMap[f.name] && abnMap[f.name].abnormal)
      })
      for (const [name, info] of Object.entries(abnMap)) {
        abnormalMap.set(name, info)
      }
      // 异常包排到最前，非异常包保持原有 status 优先级
      // 异常包排到最前，其余保持 Go 原序
      const stableAbnormalSort = (arr) => {
        // 使用稳定排序：只把 abnormal 项移到前面
        const abnormal = arr.filter(it => it.abnormal)
        const normal = arr.filter(it => !it.abnormal)
        arr.splice(0, arr.length, ...abnormal, ...normal)
      }
      stableAbnormalSort(data.casks)
      stableAbnormalSort(data.formulae)
    } catch (err) {
      console.error('异常检测失败:', err); showToast('异常检测失败，请重启应用', 'error')
    }
  }

  // 从缓存的 abnormalMap 重新应用异常标记到 data 中的包（不发起 Go RPC，零开销）
  function applyAbnormalFlags() {
    if (abnormalMap.size === 0) return
    data.casks.forEach(c => {
      const info = abnormalMap.get(c.name)
      c.abnormal = !!(info && info.abnormal)
    })
    data.formulae.forEach(f => {
      const info = abnormalMap.get(f.name)
      f.abnormal = !!(info && info.abnormal)
    })
    // 异常包排到最前，非异常包保持原有 status 优先级
    const statusPri = { started: 1, stopped: 2, none: 3, none_tool: 4 }
    const abnormalFirst = (a, b) => {
      if (a.abnormal !== b.abnormal) return a.abnormal ? -1 : 1
      if (a.status !== b.status) return (statusPri[a.status] || 5) - (statusPri[b.status] || 5)
      return a.name.localeCompare(b.name)
    }
    data.casks.sort(abnormalFirst)
    data.formulae.sort(abnormalFirst)
  }

  // ======================== 确认弹窗 ========================

  function showConfirm(config) {
    return new Promise((resolve) => {
      Object.assign(confirmDialog, {
        show: true,
        title: config.title || '',
        message: config.message || '',
        extra: config.extra || '',
        type: config.type || 'danger',
        showCheckbox: config.showCheckbox || false,
        checkboxLabel: config.checkboxLabel || '',
        confirmText: config.confirmText || '确认',
        cancelText: config.cancelText || '取消',
        resolve,
      })
    })
  }

  function confirmResult(confirmed, checkboxValue) {
    if (confirmDialog.resolve) {
      confirmDialog.resolve({ confirmed, checkboxValue })
    }
    confirmDialog.show = false
    confirmDialog.resolve = null
    confirmDialog.confirmDisabled = false
  }

  // ======================== 卸载 ========================

  async function handleUninstall(item, isCask) {
    const key = `uninstall-${item.name}`
    if (processingMap.has(key)) return

    const isAbnormal = item.abnormal

    // 弹窗立即显示，依赖信息后台加载（避免 3-4 秒等待）
    const confirmPromise = showConfirm({
      title: isAbnormal ? `强制卸载 "${item.name}"？` : `卸载 "${item.name}"？`,
      message: isAbnormal
        ? '此包的文件可能已被手动删除，将使用强制卸载。'
        : `确定要卸载 ${item.name} (${item.version || ''}) 吗？此操作不可撤销。`,
      extra: '',
      type: 'danger',
      showCheckbox: true,
      checkboxLabel: '同时运行 brew autoremove 清理孤立依赖',
      confirmText: isAbnormal ? '强制卸载' : '卸载',
      cancelText: '取消',
    })

    // 后台异步获取依赖信息（确认按钮禁用中，等依赖加载完才可点击）
    confirmDialog.confirmDisabled = true
    confirmDialog.extra = '正在检查依赖关系...'
    GetPackageDependencies(item.name, isCask).then(depResult => {
      if (!confirmDialog.show) return
      if (depResult.success && depResult.data) {
        const revDeps = depResult.data.reverseDependencies || depResult.data.ReverseDependencies || []
        if (revDeps.length > 0) {
          confirmDialog.extra = '⚠️ 以下已安装的包依赖此包，卸载可能影响它们：\n' + revDeps.join(', ')
        } else {
          confirmDialog.extra = ''
        }
      } else {
        confirmDialog.extra = ''
      }
      confirmDialog.confirmDisabled = false
    }).catch(() => {
      confirmDialog.confirmDisabled = false
      confirmDialog.extra = ''
    })

    const result = await confirmPromise
    if (!result || !result.confirmed) return

    processingMap.set(key, true)
    processingMap.set(item.name, true)
    try {
      const res = await UninstallPackage(item.name, isCask, isAbnormal)
      showToast(res.message, res.success ? 'success' : 'error')

      if (res.success) {
        if (result.checkboxValue) {
          await handleAutoremove()
        }
        await refreshCurrentTab()
        // 卸载后重新检测异常
        await detectAbnormalPackages()
      }
    } catch (err) {
      showToast(`卸载失败: ${err}`, 'error')
    } finally {
      processingMap.delete(key)
      processingMap.delete(item.name)
    }
  }

  async function handleAutoremove() {
    const key = 'autoremove'
    if (processingMap.has(key)) return
    processingMap.set(key, true)
    try {
      const result = await Autoremove()
      showToast(result.message, result.success ? 'success' : 'error')
    } catch (err) {
      showToast(`清理失败: ${err}`, 'error')
    } finally {
      processingMap.delete(key)
    }
  }

  // ======================== Tap 管理方法 ========================

  async function handleAddTap(tapName) {
    const key = `tap-add-${tapName}`
    if (processingMap.has(key)) return
    processingMap.set(key, true)

    try {
      const result = await AddTap(tapName)
      showToast(result.message, result.success ? 'success' : 'error')
      if (result.success) {
        await refreshTaps()
      }
    } catch (err) {
      showToast("添加 tap 失败: " + err, 'error')
    } finally {
      processingMap.delete(key)
    }
  }

  async function handleRemoveTap(tapName) {
    const key = `tap-remove-${tapName}`
    if (processingMap.has(key)) return
    processingMap.set(key, true)

    try {
      const result = await RemoveTap(tapName)
      showToast(result.message, result.success ? 'success' : 'error')
      if (result.success) {
        await refreshTaps()
      }
    } catch (err) {
      showToast("移除 tap 失败: " + err, 'error')
    } finally {
      processingMap.delete(key)
    }
  }

  async function handleUpdateTap(tapName) {
    const key = `tap-update-${tapName}`
    if (processingMap.has(key)) return
    processingMap.set(key, true)

    try {
      const result = await UpdateTap(tapName)
      showToast(result.message, result.success ? 'success' : 'error')
    } catch (err) {
      showToast("更新 tap 失败: " + err, 'error')
    } finally {
      processingMap.delete(key)
    }
  }

  async function handleUpdateAllTaps() {
    const key = 'tap-update-all'
    if (processingMap.has(key)) return
    processingMap.set(key, true)

    try {
      const result = await UpdateAllTaps()
      showToast(result.message, result.success ? 'success' : 'error')
      if (result.success) {
        await refreshTaps()
      }
    } catch (err) {
      showToast("更新所有 taps 失败: " + err, 'error')
    } finally {
      processingMap.delete(key)
    }
  }

  // 统计信息
  const stats = computed(() => ({
    gui: data.casks.length,
    tui: data.formulae.length,
    taps: data.taps.length,
    docker: dockerCount.value
  }))

  // 更新 Docker 容器数量
  async function updateDockerCount() {
    try {
      const result = await GetDockerContainers()
      setDockerCount(result)
    } catch (err) {
      console.error('获取 Docker 数量失败:', err)
    }
  }

  return {
    data,
    currentTab,
    setCurrentTab,
    searchQuery,
    processingMap,
    toast,
    stats,
    refreshProgress, // 自动刷新进度状态
    filteredFormulae,
    filteredCasks,
    abnormalMap,
    confirmDialog,
    updateList,
    refreshCurrentTab,
    refreshCasks,
    refreshFormulae,
    refreshTaps,
    startAutoRefresh,
    stopAutoRefresh,
    handleService,
    handleRestart,
    showToast,
    detectAbnormalPackages,
    handleUninstall,
    handleAutoremove,
    showConfirm,
    confirmResult,
    handleAddTap,
    handleRemoveTap,
    handleUpdateTap,
    handleUpdateAllTaps,
    updateDockerCount
  }
}
