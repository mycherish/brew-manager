package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

// App struct
type App struct {
	ctx context.Context
}

// BrewPackage 定义一个结构体，方便前端使用
type BrewPackage struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Status   string `json:"status"`   // "started", "stopped", 或 "none" (不是服务)
	Abnormal bool   `json:"abnormal"` // 文件缺失标记
}

type BrewData struct {
	Formulae []BrewPackage `json:"formulae"`
	Casks    []BrewPackage `json:"casks"`
	Taps     []BrewTap     `json:"taps"` // 新增：tap 列表
}
type ServiceInfo struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// BrewTap 定义 Homebrew tap 的数据结构
type BrewTap struct {
	Name        string `json:"name"`        // tap 名称，如 "shivammathur/php"
	URL         string `json:"url"`         // tap 的 Git URL
	Description string `json:"description"` // tap 描述（可选）
}

// ActionResponse 操作结果返回
type ActionResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// AbnormalInfo 异常包信息
type AbnormalInfo struct {
	Name     string `json:"name"`
	Abnormal bool   `json:"abnormal"`
	Reason   string `json:"reason"`
}

// DependencyInfo 包的依赖信息
type DependencyInfo struct {
	Dependencies        []string `json:"dependencies"`
	ReverseDependencies []string `json:"reverseDependencies"`
}

// cask 名称与 App 名称的映射表（包名和 .app 名称不一致时使用）
var mismatchedAppNames = map[string]string{
	"iterm2":             "iTerm",
	"docker-desktop":     "Docker",
	"google-chrome":      "Google Chrome",
	"visual-studio-code": "Visual Studio Code",
	"dbeaver-community":  "DBeaver",
	"cc-switch":          "CC Switch",
	"alt-tab":            "AltTab",
	"wailbrew":           "WailBrew",
}

// 获取 brew 的路径
func getBrewPath() string {
	// 检查 M1/M2 路径
	if _, err := os.Stat("/opt/homebrew/bin/brew"); err == nil {
		return "/opt/homebrew/bin/brew"
	}
	// 检查 Intel 路径
	if _, err := os.Stat("/usr/local/bin/brew"); err == nil {
		return "/usr/local/bin/brew"
	}
	return "brew" // 保底方案
}

const commandTimeout = 15 * time.Second

func commandOutput(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()

	return exec.CommandContext(ctx, name, args...).Output()
}

func commandCombinedOutput(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()

	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

// GetBrewData 获取 brew 数据
func (a *App) GetBrewData() BrewData {
	// 1. 获取所有服务状态
	services := make(map[string]string)
	serviceRaw, _ := commandOutput(getBrewPath(), "services", "info", "--all", "--json")
	var serviceList []ServiceInfo
	json.Unmarshal(serviceRaw, &serviceList)
	for _, s := range serviceList {
		services[s.Name] = s.Status
	}

	// 2. 获取 taps 数据
	taps := a.GetBrewTaps()

	// 3. 获取并包装数据
	return BrewData{
		Formulae: fetchWithStatus("--formula", services),
		Casks:    fetchWithStatus("--cask", services),
		Taps:     taps,
	}
}

// GetBrewFormulae 仅获取已安装的 formulae（命令行工具），用于 Tab 刷新
func (a *App) GetBrewFormulae() []BrewPackage {
	services := getServiceStatusMap()
	return fetchWithStatus("--formula", services)
}

// GetBrewCasks 仅获取已安装的 casks（GUI 应用），用于 Tab 刷新
func (a *App) GetBrewCasks() []BrewPackage {
	services := getServiceStatusMap()
	return fetchWithStatus("--cask", services)
}

// getServiceStatusMap 获取所有服务状态的映射表（公共提取）
func getServiceStatusMap() map[string]string {
	services := make(map[string]string)
	serviceRaw, _ := commandOutput(getBrewPath(), "services", "info", "--all", "--json")
	var serviceList []ServiceInfo
	json.Unmarshal(serviceRaw, &serviceList)
	for _, s := range serviceList {
		services[s.Name] = s.Status
	}
	return services
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// 重点：为 GUI 进程手动注入 PATH，否则执行 brew 命令会卡死或直接报错找不到命令
	path := os.Getenv("PATH")
	// 兼容 M1/M2/M3 和 Intel Mac，同时保留原有路径
	newPath := "/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin:" + path
	os.Setenv("PATH", newPath)
	os.Setenv("HOMEBREW_NO_AUTO_UPDATE", "1")
	os.Setenv("HOMEBREW_NO_ENV_HINTS", "1")
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// brew list 命令并返回字符串数组
func fetchWithStatus(flag string, serviceMap map[string]string) []BrewPackage {
	brewPath := getBrewPath()

	// 1. 优先使用 brew list --versions <flag>（含版本号）
	out, _ := commandOutput(brewPath, "list", "--versions", flag)
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")

	// 2. 如果 --versions 失败（Homebrew 某些版本有 bug），fallback 到 brew list <flag>（仅名称）
	fallbackMode := false
	if len(lines) == 0 || (len(lines) == 1 && strings.TrimSpace(lines[0]) == "") {
		out, _ = commandOutput(brewPath, "list", flag)
		lines = strings.Split(strings.TrimSpace(string(out)), "\n")
		fallbackMode = true
	}

	var packages []BrewPackage

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		var name, version string
		if fallbackMode || len(parts) < 2 {
			// fallback 模式：每行只有一个名称，版本未知
			name = parts[0]
			version = ""
		} else {
			name = parts[0]
			version = strings.Join(parts[1:], " ")
		}

		status, isService := serviceMap[name]
		if !isService {
			status = "none_tool" // 普通工具，没有服务状态，服务停止会显示 none
		}

		packages = append(packages, BrewPackage{
			Name:    name,
			Version: version,
			Status:  status,
		})
	}
	// --- 排序逻辑开始 ---
	sort.Slice(packages, func(i, j int) bool {
		// 定义状态权重
		priority := map[string]int{
			"started":   1,
			"stopped":   2,
			"none":      3,
			"none_tool": 4,
		}

		// 如果状态不同，按优先级排（1最小，排最前）
		if packages[i].Status != packages[j].Status {
			return priority[packages[i].Status] < priority[packages[j].Status]
		}
		// 如果状态相同，按名称字母顺序排
		return packages[i].Name < packages[j].Name
	})
	// --- 排序逻辑结束 ---
	return packages
}

// StartService 启动指定的 Brew 服务
func (a *App) StartService(name string) ActionResponse {
	// 执行命令: brew services start <name>
	out, err := exec.Command(getBrewPath(), "services", "start", name).CombinedOutput()
	if err != nil {
		// 这样即使失败，也会把错误信息返回给前端的 alert
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("后端执行失败: %v, 输出: %s", err, string(out)),
		}
	}
	return ActionResponse{Success: true, Message: "服务 " + name + "已启动"}
}

// StopService 停止指定的 Brew 服务
func (a *App) StopService(name string) ActionResponse {
	// 执行命令: brew services stop <name>
	out, err := exec.Command(getBrewPath(), "services", "stop", name).CombinedOutput()
	if err != nil {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("停止失败(%v): %s", err, string(out)),
		}
		// return ActionResponse{Success: false, Message: "停止失败：" + err.Error()}
	}
	return ActionResponse{Success: true, Message: "服务 " + name + "已停止"}
}

// findAppPath 根据 cask 名称查找对应的 .app 路径
// 返回空字符串表示未找到（可能已被手动删除）
func findAppPath(appName string) string {
	homeDir, _ := os.UserHomeDir()
	appDirs := []string{"/Applications"}
	if homeDir != "" {
		appDirs = append(appDirs, filepath.Join(homeDir, "Applications"))
	}

	// 1. 生成可能的 App 搜索名称
	searchNames := []string{appName}
	if realName, ok := mismatchedAppNames[appName]; ok {
		searchNames = append(searchNames, realName)
	}

	// 补充常规变形：首字母大写、全大写
	searchNames = append(searchNames, capitalize(appName))
	searchNames = append(searchNames, strings.ToUpper(appName))

	// --- 第一阶段：尝试所有已知可能的精确路径 ---
	for _, appDir := range appDirs {
		for _, name := range searchNames {
			path := filepath.Join(appDir, name+".app")
			if _, err := os.Stat(path); err == nil {
				return path
			}
		}
	}

	// --- 第二阶段：如果还没找到，才进行谨慎的模糊匹配 ---
	for _, appDir := range appDirs {
		files, _ := os.ReadDir(appDir)
		for _, f := range files {
			fileName := f.Name()
			if strings.HasSuffix(fileName, ".app") &&
				strings.Contains(strings.ToLower(fileName), strings.ToLower(appName)) {
				return filepath.Join(appDir, fileName)
			}
		}
	}

	return ""
}

// GetAppIcon 获取应用的图标并转为 Base64
func (a *App) GetAppIcon(appName string) string {
	appPath := findAppPath(appName)
	if appPath == "" {
		return ""
	}

	// 1. 读取 Info.plist 定位图标
	iconFileName := "AppIcon.icns" // 默认
	plistPath := filepath.Join(appPath, "Contents", "Info.plist")
	if data, err := os.ReadFile(plistPath); err == nil {
		content := string(data)
		if idx := strings.Index(content, "CFBundleIconFile"); idx != -1 {
			sub := content[idx:]
			start := strings.Index(sub, "<string>") + 8
			end := strings.Index(sub, "</string>")
			if start > 7 && end > start {
				iconFileName = sub[start:end]
				if !strings.HasSuffix(iconFileName, ".icns") {
					iconFileName += ".icns"
				}
			}
		}
	}

	iconPath := filepath.Join(appPath, "Contents", "Resources", iconFileName)
	// 兜底方案：如果指定的图标不存在，扫描 Resources 下任何一个 .icns
	if _, err := os.Stat(iconPath); err != nil {
		resFiles, _ := os.ReadDir(filepath.Join(appPath, "Contents", "Resources"))
		for _, rf := range resFiles {
			if strings.HasSuffix(strings.ToLower(rf.Name()), ".icns") {
				iconPath = filepath.Join(appPath, "Contents", "Resources", rf.Name())
				break
			}
		}
	}

	// 2. 转换并返回 (带唯一 AppName 的临时文件防止图标错乱)
	tmpPng := filepath.Join(os.TempDir(), fmt.Sprintf("icon_%s.png", appName))
	defer os.Remove(tmpPng)

	cmd := exec.Command("sips", "-s", "format", "png", iconPath, "--out", tmpPng)
	if err := cmd.Run(); err != nil {
		return ""
	}

	imgData, _ := os.ReadFile(tmpPng)
	return base64.StdEncoding.EncodeToString(imgData)
}

// GetAppIcons 批量获取应用图标，一次 RPC 替代 N 次，显著减少加载时间
func (a *App) GetAppIcons(names []string) map[string]string {
	result := make(map[string]string, len(names))
	for _, name := range names {
		result[name] = a.GetAppIcon(name)
	}
	return result
}

func capitalize(s string) string {
	if s == "" {
		return ""
	}
	// 将字符串转为 rune 切片以正确处理 Unicode 字符
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// RestartService 重启服务
func (a *App) RestartService(name string) ActionResponse {
	cmd := exec.Command(getBrewPath(), "services", "restart", name)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("重启失败: %s", string(out)),
		}
	}
	return ActionResponse{
		Success: true,
		Message: fmt.Sprintf("服务 %s 已重启", name),
	}
}

// ------------------------ Tap 管理功能 ------------------------

// GetBrewTaps 获取所有已安装的 taps（批量优化：一次性获取所有 tap 信息）
func (a *App) GetBrewTaps() []BrewTap {
	brewPath := getBrewPath()
	// 1. 先用 brew tap 获取已安装的 tap 名称列表（廉价操作）
	output, err := commandOutput(brewPath, "tap")
	if err != nil {
		return []BrewTap{}
	}

	tapNames := strings.Split(strings.TrimSpace(string(output)), "\n")
	var validNames []string
	for _, name := range tapNames {
		name = strings.TrimSpace(name)
		if name != "" {
			validNames = append(validNames, name)
		}
	}

	if len(validNames) == 0 {
		return []BrewTap{}
	}

	// 2. 一次性调用 brew tap-info --json <all_names> 获取所有 tap 详情
	args := append([]string{"tap-info", "--json"}, validNames...)
	infoOutput, err := commandOutput(brewPath, args...)
	if err != nil {
		// 如果批量查询失败，退回到只返回名称的结果
		var fallback []BrewTap
		for _, name := range validNames {
			fallback = append(fallback, BrewTap{Name: name})
		}
		return fallback
	}

	// 3. 解析批量 JSON 结果
	var tapInfos []struct {
		Name        string `json:"name"`
		Remote      string `json:"remote"`
		Description string `json:"desc"`
	}
	if json.Unmarshal(infoOutput, &tapInfos) != nil {
		// JSON 解析失败，退回基础结果
		var fallback []BrewTap
		for _, name := range validNames {
			fallback = append(fallback, BrewTap{Name: name})
		}
		return fallback
	}

	// 4. 构建 name -> tapInfo 的映射
	infoMap := make(map[string]struct {
		Name        string `json:"name"`
		Remote      string `json:"remote"`
		Description string `json:"desc"`
	}, len(tapInfos))
	for _, info := range tapInfos {
		infoMap[info.Name] = info
	}

	// 5. 按原始顺序组装结果
	var taps []BrewTap
	for _, name := range validNames {
		tap := BrewTap{Name: name}
		if info, ok := infoMap[name]; ok {
			tap.URL = info.Remote
			tap.Description = info.Description
		}
		taps = append(taps, tap)
	}

	return taps
}

// getTapNameList 获取 tap 名称列表（轻量操作，仅 brew tap）
func getTapNameList() []string {
	brewPath := getBrewPath()
	output, err := commandOutput(brewPath, "tap")
	if err != nil {
		return nil
	}
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			names = append(names, line)
		}
	}
	return names
}

// AddTap 添加新的 tap
func (a *App) AddTap(tapName string) ActionResponse {
	brewPath := getBrewPath()

	// 检查 tap 是否已经存在（轻量检查，仅 brew tap 获取名称列表）
	for _, name := range getTapNameList() {
		if name == tapName {
			return ActionResponse{
				Success: false,
				Message: fmt.Sprintf("Tap '%s' 已经存在", tapName),
			}
		}
	}

	// 执行 brew tap 命令添加 tap
	cmd := exec.Command(brewPath, "tap", tapName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("添加 tap 失败: %s", string(output)),
		}
	}

	return ActionResponse{
		Success: true,
		Message: fmt.Sprintf("Tap '%s' 添加成功", tapName),
	}
}

// RemoveTap 移除 tap
func (a *App) RemoveTap(tapName string) ActionResponse {
	brewPath := getBrewPath()

	// 执行 brew untap 命令移除 tap
	cmd := exec.Command(brewPath, "untap", tapName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("移除 tap 失败: %s", string(output)),
		}
	}

	return ActionResponse{
		Success: true,
		Message: fmt.Sprintf("Tap '%s' 移除成功", tapName),
	}
}

// UpdateTap 更新指定 tap
func (a *App) UpdateTap(tapName string) ActionResponse {
	brewPath := getBrewPath()

	// 检查 tap 是否存在（轻量检查）
	found := false
	for _, name := range getTapNameList() {
		if name == tapName {
			found = true
			break
		}
	}

	if !found {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("Tap '%s' 不存在", tapName),
		}
	}

	// 执行 brew tap 命令更新 tap
	cmd := exec.Command(brewPath, "tap", "--repair", tapName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("更新 tap 失败: %s", string(output)),
		}
	}

	return ActionResponse{
		Success: true,
		Message: fmt.Sprintf("Tap '%s' 更新成功", tapName),
	}
}

// UpdateAllTaps 更新所有 taps
func (a *App) UpdateAllTaps() ActionResponse {
	brewPath := getBrewPath()

	// 执行 brew update 命令更新所有 taps
	cmd := exec.Command(brewPath, "update")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("更新所有 taps 失败: %s", string(output)),
		}
	}

	return ActionResponse{
		Success: true,
		Message: "所有 taps 更新成功",
	}
}

// GetTapPackageCount 获取 tap 中的 package 数量（formulae + casks）
func (a *App) GetTapPackageCount(tapName string) map[string]int {
	result := map[string]int{
		"formulae": 0,
		"casks":    0,
	}

	brewPath := getBrewPath()

	// 获取 tap 中的 formulae
	cmd := exec.Command(brewPath, "info", "--json=v2", tapName)
	output, err := cmd.Output()
	if err == nil {
		var info struct {
			Casks    []interface{} `json:"casks"`
			Formulae []interface{} `json:"formulae"`
		}
		if json.Unmarshal(output, &info) == nil {
			result["formulae"] = len(info.Formulae)
			result["casks"] = len(info.Casks)
		}
	}

	return result
}

// SearchPackages 搜索可安装的软件包和 tap
func (a *App) SearchPackages(query string) map[string]interface{} {
	brewPath := getBrewPath()

	// 搜索 formulae
	formulaCmd := exec.Command(brewPath, "search", "--formula", query)
	formulaOutput, _ := formulaCmd.Output()

	// 搜索 casks
	caskCmd := exec.Command(brewPath, "search", "--cask", query)
	caskOutput, _ := caskCmd.Output()

	// 解析结果
	formulae := parseSearchResults(string(formulaOutput))
	casks := parseSearchResults(string(caskOutput))

	// 搜索 taps（通过 GitHub API 搜索 homebrew- 开头的仓库）
	taps := a.searchTaps(query)

	return map[string]interface{}{
		"formulae": formulae,
		"casks":    casks,
		"taps":     taps,
		"total":    len(formulae) + len(casks) + len(taps),
	}
}

// searchTaps 搜索可用的 taps
func (a *App) searchTaps(query string) []map[string]string {
	var taps []map[string]string

	// 使用 curl 搜索 GitHub 上 homebrew- 开头的仓库
	searchURL := fmt.Sprintf("https://api.github.com/search/repositories?q=%s+homebrew+in:name&sort=stars&order=desc&per_page=10", query)

	cmd := exec.Command("curl", "-s", "-H", "Accept: application/vnd.github.v3+json", searchURL)
	output, err := cmd.Output()
	if err != nil {
		return taps
	}

	var result struct {
		Items []struct {
			FullName    string `json:"full_name"`
			Description string `json:"description"`
			HTMLURL     string `json:"html_url"`
			Stargazers  int    `json:"stargazers_count"`
		} `json:"items"`
	}

	if json.Unmarshal(output, &result) == nil {
		for _, item := range result.Items {
			// 只返回包含 homebrew- 的仓库
			if strings.Contains(item.FullName, "homebrew-") {
				tapName := strings.Replace(item.FullName, "homebrew-", "", 1)
				tapName = strings.Replace(tapName, "/homebrew-", "/", 1)
				taps = append(taps, map[string]string{
					"name":        tapName,
					"fullName":    item.FullName,
					"description": item.Description,
					"url":         item.HTMLURL,
					"stars":       fmt.Sprintf("%d", item.Stargazers),
				})
			}
		}
	}

	return taps
}

// parseSearchResults 解析搜索结果
func parseSearchResults(output string) []string {
	var results []string
	lines := strings.Split(strings.TrimSpace(output), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		// 跳过空行和提示信息
		if line == "" || strings.Contains(line, "==>") || strings.Contains(line, " formulae") || strings.Contains(line, " casks") {
			continue
		}
		results = append(results, line)
	}

	return results
}

// InstallPackage 安装软件包
func (a *App) InstallPackage(name string, isCask bool) ActionResponse {
	brewPath := getBrewPath()

	// 先搜索确认包是否存在
	searchResult := a.SearchPackages(name)
	formulae := searchResult["formulae"].([]string)
	casks := searchResult["casks"].([]string)

	// 检查是否找到完全匹配或包含该名称的包
	found := false
	if !isCask {
		for _, f := range formulae {
			if f == name {
				found = true
				break
			}
		}
	} else {
		for _, c := range casks {
			if c == name {
				found = true
				break
			}
		}
	}

	if !found {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("未找到软件包 '%s'，请先搜索确认", name),
		}
	}

	// 执行安装命令
	var cmd *exec.Cmd
	if isCask {
		cmd = exec.Command(brewPath, "install", "--cask", name)
	} else {
		cmd = exec.Command(brewPath, "install", name)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("安装失败: %s", string(output)),
		}
	}

	return ActionResponse{
		Success: true,
		Message: fmt.Sprintf("'%s' 安装成功", name),
	}
}

// ------------------------ 卸载与异常检测 ------------------------

// UninstallPackage 卸载软件包
// 如果是运行中的服务，会先停止再卸载
// force 为 true 时使用 --force 标志（适用于异常包）
func (a *App) UninstallPackage(name string, isCask bool, force bool) ActionResponse {
	brewPath := getBrewPath()

	// 1. 如果是服务型工具且正在运行，先停止
	services := getServiceStatusMap()
	if status, ok := services[name]; ok && status == "started" {
		stopOut, stopErr := exec.Command(brewPath, "services", "stop", name).CombinedOutput()
		if stopErr != nil {
			return ActionResponse{
				Success: false,
				Message: fmt.Sprintf("停止服务失败: %s", string(stopOut)),
			}
		}
	}

	// 2. 构建卸载命令
	args := []string{"uninstall"}
	if isCask {
		args = append(args, "--cask")
	}
	if force {
		args = append(args, "--force")
	}
	args = append(args, name)

	cmd := exec.Command(brewPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("卸载失败: %s", string(output)),
		}
	}

	return ActionResponse{
		Success: true,
		Message: fmt.Sprintf("'%s' 已成功卸载", name),
	}
}

// DetectAbnormalPackages 检测异常包：当前仅覆盖 GUI cask（.app 已从 /Applications 删除但 brew 仍有记录）
// formulae 的异常标记暂未实现
func (a *App) DetectAbnormalPackages() map[string]AbnormalInfo {
	result := make(map[string]AbnormalInfo)

	// 只检测 GUI casks：用 findAppPath + Caskroom 扫描（不需要 brew list --cask，速度快）
	casks := fetchWithStatus("--cask", nil)
	for _, cask := range casks {
		// 如果 findAppPath 找不到 .app，检查 Caskroom 中是否有 .app 文件
		if findAppPath(cask.Name) != "" {
			continue // .app 还在，正常
		}
		// /Applications 下没有 .app → 检查 Caskroom 中是否有 .app 记录
		caskroomDir := filepath.Join("/opt/homebrew/Caskroom", cask.Name)
		hasApp := false
		if entries, err := os.ReadDir(caskroomDir); err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					// 每个版本号子目录
					verDir := filepath.Join(caskroomDir, entry.Name())
					verFiles, _ := os.ReadDir(verDir)
					for _, vf := range verFiles {
						if strings.HasSuffix(vf.Name(), ".app") {
							hasApp = true
							break
						}
					}
				}
				if hasApp {
					break
				}
			}
		}
		if hasApp {
			// Caskroom 有 .app 但 /Applications 下没有 → 被手动删除了
			result[cask.Name] = AbnormalInfo{
				Name:     cask.Name,
				Abnormal: true,
				Reason:   "应用已从 /Applications 删除，但 brew 数据库仍有记录",
			}
		}
	}

	return result
}

// GetPackageDependencies 获取包的依赖和反向依赖信息
func (a *App) GetPackageDependencies(name string, isCask bool) ActionResponse {
	brewPath := getBrewPath()

	var depArgs []string
	if isCask {
		depArgs = []string{"deps", "--cask", "--installed", name}
	} else {
		depArgs = []string{"deps", "--installed", name}
	}

	// 正向依赖
	depsOutput, _ := commandOutput(brewPath, depArgs...)
	var deps []string
	for _, line := range strings.Split(strings.TrimSpace(string(depsOutput)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			deps = append(deps, line)
		}
	}

	// 反向依赖（哪些包依赖此包）
	revArgs := []string{"uses", "--installed"}
	if isCask {
		revArgs = append(revArgs, "--cask")
	}
	revArgs = append(revArgs, name)
	revOutput, _ := commandOutput(brewPath, revArgs...)
	var revDeps []string
	for _, line := range strings.Split(strings.TrimSpace(string(revOutput)), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			revDeps = append(revDeps, line)
		}
	}

	return ActionResponse{
		Success: true,
		Message: "获取依赖信息成功",
		Data: DependencyInfo{
			Dependencies:        deps,
			ReverseDependencies: revDeps,
		},
	}
}

// Autoremove 清理因卸载而产生的孤立依赖
func (a *App) Autoremove() ActionResponse {
	brewPath := getBrewPath()
	cmd := exec.Command(brewPath, "autoremove")
	output, err := cmd.CombinedOutput()
	outStr := strings.TrimSpace(string(output))

	if err != nil {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("清理失败: %s", outStr),
		}
	}

	if outStr == "" {
		return ActionResponse{
			Success: true,
			Message: "没有孤立依赖需要清理",
		}
	}

	return ActionResponse{
		Success: true,
		Message: fmt.Sprintf("清理完成:\n%s", outStr),
	}
}

// ------------------------ Docker 容器管理功能 ------------------------

// DockerContainer Docker 容器信息
type DockerContainer struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Image  string `json:"image"`
	Status string `json:"status"` // "running", "exited", "paused", etc.
	State  string `json:"state"`  // 容器状态
	Ports  string `json:"ports"`  // 端口映射
}

// GetDockerContainers 获取所有 Docker 容器
func (a *App) GetDockerContainers() ActionResponse {
	// 检查 docker 命令是否存在
	if _, err := exec.LookPath("docker"); err != nil {
		return ActionResponse{Success: false, Message: "Docker 未安装"}
	}

	containers, err := parseDockerContainers()
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "Is the docker daemon running") || strings.Contains(errMsg, "Cannot connect to the Docker daemon") {
			return ActionResponse{Success: false, Message: "Docker 未启动", Data: "not_running"}
		}
		if strings.Contains(errMsg, "permission denied") {
			return ActionResponse{Success: false, Message: "Docker 权限不足，请检查用户组设置"}
		}
		return ActionResponse{Success: false, Message: fmt.Sprintf("Docker 错误: %s", errMsg)}
	}

	return ActionResponse{Success: true, Data: containers}
}

// parseDockerContainers 执行 docker ps -a --format json 并解析容器列表
func parseDockerContainers() ([]DockerContainer, error) {
	output, err := commandCombinedOutput("docker", "ps", "-a", "--format", "json")
	if err != nil {
		return nil, fmt.Errorf("%s", string(output))
	}

	var containers []DockerContainer
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		var c struct {
			ID     string `json:"ID"`
			Names  string `json:"Names"`
			Image  string `json:"Image"`
			Status string `json:"Status"`
			State  string `json:"State"`
			Ports  string `json:"Ports"`
		}
		// 将json字符串转换为结构体
		if json.Unmarshal([]byte(line), &c) != nil {
			continue
		}
		containers = append(containers, DockerContainer{
			ID: c.ID, Name: c.Names, Image: c.Image,
			Status: c.Status, State: c.State, Ports: c.Ports,
		})
	}
	return containers, nil
}

// shortID 安全截取容器 ID（防止越界 panic）
func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

// StartDockerContainer 启动 Docker 容器
func (a *App) StartDockerContainer(containerID string) ActionResponse {
	cmd := exec.Command("docker", "start", containerID)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("启动失败: %s", string(output)),
		}
	}
	return ActionResponse{
		Success: true,
		Message: fmt.Sprintf("容器 %s 已启动", shortID(containerID)),
	}
}

// StopDockerContainer 停止 Docker 容器
func (a *App) StopDockerContainer(containerID string) ActionResponse {
	cmd := exec.Command("docker", "stop", containerID)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return ActionResponse{
			Success: false,
			Message: fmt.Sprintf("停止失败: %s", string(output)),
		}
	}
	return ActionResponse{
		Success: true,
		Message: fmt.Sprintf("容器 %s 已停止", shortID(containerID)),
	}
}

// StartDocker 启动 Docker Desktop 应用
func (a *App) StartDocker() ActionResponse {
	// 检查 Docker Desktop 是否已安装
	dockerAppPaths := []string{
		"/Applications/Docker.app",
		os.ExpandEnv("$HOME/Applications/Docker.app"),
	}
	var dockerAppPath string
	for _, p := range dockerAppPaths {
		if _, err := os.Stat(p); err == nil {
			dockerAppPath = p
			break
		}
	}
	if dockerAppPath == "" {
		return ActionResponse{Success: false, Message: "未找到 Docker Desktop，请先安装"}
	}

	// 使用 open 命令启动 Docker Desktop
	cmd := exec.Command("open", "-a", "Docker")
	if err := cmd.Start(); err != nil {
		return ActionResponse{Success: false, Message: fmt.Sprintf("启动 Docker Desktop 失败: %v", err)}
	}

	return ActionResponse{Success: true, Message: "Docker Desktop 正在启动，请稍候..."}
}

// ------------------------ 一键启动面板 (LaunchPad) ------------------------

// LaunchGroup 服务组配置
type LaunchGroup struct {
	Name             string   `json:"name"`
	BrewServices     []string `json:"brew_services"`
	DockerContainers []string `json:"docker_containers"`
}

// LaunchItemResult 单个启动结果
type LaunchItemResult struct {
	Name    string `json:"name"`
	Type    string `json:"type"` // "brew" 或 "docker"
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// launchGroupsConfigPath 获取服务组配置文件的路径
func launchGroupsConfigPath() string {
	home, _ := os.UserHomeDir()
	configDir := filepath.Join(home, ".brew-manager")
	os.MkdirAll(configDir, 0755)
	return filepath.Join(configDir, "launch-groups.json")
}

// loadLaunchGroups 从配置文件加载服务组列表
func loadLaunchGroups() []LaunchGroup {
	path := launchGroupsConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return []LaunchGroup{}
	}
	var groups []LaunchGroup
	if json.Unmarshal(data, &groups) != nil {
		return []LaunchGroup{}
	}
	return groups
}

// findLaunchGroup 按名称查找服务组，未找到时返回 error
func findLaunchGroup(name string) (*LaunchGroup, error) {
	groups := loadLaunchGroups()
	for i := range groups {
		if groups[i].Name == name {
			return &groups[i], nil
		}
	}
	return nil, fmt.Errorf("服务组 '%s' 不存在", name)
}

// saveLaunchGroups 保存服务组列表到配置文件
func saveLaunchGroups(groups []LaunchGroup) error {
	path := launchGroupsConfigPath()
	data, err := json.MarshalIndent(groups, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// GetLaunchGroups 获取所有服务组
func (a *App) GetLaunchGroups() []LaunchGroup {
	return loadLaunchGroups()
}

// SaveLaunchGroup 保存或更新一个服务组
func (a *App) SaveLaunchGroup(name string, brewServices []string, dockerContainers []string) ActionResponse {
	if name == "" {
		return ActionResponse{Success: false, Message: "服务组名称不能为空"}
	}

	groups := loadLaunchGroups()

	// 查找是否已存在同名组，存在则更新
	found := false
	for i, g := range groups {
		if g.Name == name {
			groups[i].BrewServices = brewServices
			groups[i].DockerContainers = dockerContainers
			found = true
			break
		}
	}
	if !found {
		groups = append(groups, LaunchGroup{
			Name:             name,
			BrewServices:     brewServices,
			DockerContainers: dockerContainers,
		})
	}

	if err := saveLaunchGroups(groups); err != nil {
		return ActionResponse{Success: false, Message: fmt.Sprintf("保存失败: %v", err)}
	}

	return ActionResponse{Success: true, Message: fmt.Sprintf("服务组 '%s' 已保存", name)}
}

// DeleteLaunchGroup 删除一个服务组
func (a *App) DeleteLaunchGroup(name string) ActionResponse {
	groups := loadLaunchGroups()
	var newGroups []LaunchGroup
	found := false
	for _, g := range groups {
		if g.Name == name {
			found = true
			continue
		}
		newGroups = append(newGroups, g)
	}
	if !found {
		return ActionResponse{Success: false, Message: fmt.Sprintf("服务组 '%s' 不存在", name)}
	}
	if err := saveLaunchGroups(newGroups); err != nil {
		return ActionResponse{Success: false, Message: fmt.Sprintf("删除失败: %v", err)}
	}
	return ActionResponse{Success: true, Message: fmt.Sprintf("服务组 '%s' 已删除", name)}
}

// RestartGroup 重启指定服务组中的所有服务（先停止再启动）
func (a *App) RestartGroup(name string) ActionResponse {
	target, err := findLaunchGroup(name)
	if err != nil {
		return ActionResponse{Success: false, Message: err.Error()}
	}

	var results []LaunchItemResult
	brewPath := getBrewPath()

	// 1. 重启 Brew 服务
	for _, svc := range target.BrewServices {
		out, err := exec.Command(brewPath, "services", "restart", svc).CombinedOutput()
		if err != nil {
			results = append(results, LaunchItemResult{
				Name: svc, Type: "brew", Success: false,
				Message: fmt.Sprintf("重启失败: %s", strings.TrimSpace(string(out))),
			})
		} else {
			results = append(results, LaunchItemResult{
				Name: svc, Type: "brew", Success: true, Message: "已重启",
			})
		}
	}

	// 2. 重启 Docker 容器
	for _, container := range target.DockerContainers {
		_, stopErr := exec.Command("docker", "stop", container).CombinedOutput()
		out, startErr := exec.Command("docker", "start", container).CombinedOutput()
		if stopErr != nil || startErr != nil {
			results = append(results, LaunchItemResult{
				Name: container, Type: "docker", Success: false,
				Message: fmt.Sprintf("重启失败: %s", strings.TrimSpace(string(out))),
			})
		} else {
			results = append(results, LaunchItemResult{
				Name: container, Type: "docker", Success: true, Message: "已重启",
			})
		}
	}

	successCount := 0
	for _, r := range results {
		if r.Success {
			successCount++
		}
	}

	return ActionResponse{
		Success: true,
		Message: fmt.Sprintf("重启服务组 '%s'：%d/%d 项成功", name, successCount, len(results)),
		Data:    results,
	}
}

// LaunchGroup 启动指定服务组中的所有服务
func (a *App) LaunchGroup(name string) ActionResponse {
	target, err := findLaunchGroup(name)
	if err != nil {
		return ActionResponse{Success: false, Message: err.Error()}
	}

	var results []LaunchItemResult
	brewPath := getBrewPath()

	// 1. 启动 Brew 服务
	for _, svc := range target.BrewServices {
		out, err := exec.Command(brewPath, "services", "start", svc).CombinedOutput()
		if err != nil {
			results = append(results, LaunchItemResult{
				Name: svc, Type: "brew", Success: false,
				Message: fmt.Sprintf("启动失败: %s", strings.TrimSpace(string(out))),
			})
		} else {
			results = append(results, LaunchItemResult{
				Name: svc, Type: "brew", Success: true, Message: "已启动",
			})
		}
	}

	// 2. 启动 Docker 容器
	for _, container := range target.DockerContainers {
		out, err := exec.Command("docker", "start", container).CombinedOutput()
		if err != nil {
			results = append(results, LaunchItemResult{
				Name: container, Type: "docker", Success: false,
				Message: fmt.Sprintf("启动失败: %s", strings.TrimSpace(string(out))),
			})
		} else {
			results = append(results, LaunchItemResult{
				Name: container, Type: "docker", Success: true, Message: "已启动",
			})
		}
	}

	// 统计结果
	successCount := 0
	for _, r := range results {
		if r.Success {
			successCount++
		}
	}

	return ActionResponse{
		Success: true,
		Message: fmt.Sprintf("服务组 '%s'：%d/%d 项成功", name, successCount, len(results)),
		Data:    results,
	}
}

// StopGroup 停止指定服务组中的所有服务
func (a *App) StopGroup(name string) ActionResponse {
	target, err := findLaunchGroup(name)
	if err != nil {
		return ActionResponse{Success: false, Message: err.Error()}
	}

	var results []LaunchItemResult
	brewPath := getBrewPath()

	// 1. 停止 Brew 服务
	for _, svc := range target.BrewServices {
		out, err := exec.Command(brewPath, "services", "stop", svc).CombinedOutput()
		if err != nil {
			results = append(results, LaunchItemResult{
				Name: svc, Type: "brew", Success: false,
				Message: fmt.Sprintf("停止失败: %s", strings.TrimSpace(string(out))),
			})
		} else {
			results = append(results, LaunchItemResult{
				Name: svc, Type: "brew", Success: true, Message: "已停止",
			})
		}
	}

	// 2. 停止 Docker 容器
	for _, container := range target.DockerContainers {
		out, err := exec.Command("docker", "stop", container).CombinedOutput()
		if err != nil {
			results = append(results, LaunchItemResult{
				Name: container, Type: "docker", Success: false,
				Message: fmt.Sprintf("停止失败: %s", strings.TrimSpace(string(out))),
			})
		} else {
			results = append(results, LaunchItemResult{
				Name: container, Type: "docker", Success: true, Message: "已停止",
			})
		}
	}

	successCount := 0
	for _, r := range results {
		if r.Success {
			successCount++
		}
	}

	return ActionResponse{
		Success: true,
		Message: fmt.Sprintf("停止组 '%s'：%d/%d 项成功", name, successCount, len(results)),
		Data:    results,
	}
}

// GetAvailableServices 获取所有可用于服务组的服务列表（仅 Brew 服务 + Docker 容器，排除非服务包）
func (a *App) GetAvailableServices() map[string]interface{} {
	// 只获取 brew services info 中有记录的服务（即真正的服务，而非普通 CLI 工具或 cask 应用）
	serviceMap := getServiceStatusMap()
	brewPath := getBrewPath()

	// 通过 brew services info --all --json 获取服务列表（自带名称和状态）
	var brewServices []BrewPackage
	serviceRaw, _ := commandOutput(brewPath, "services", "info", "--all", "--json")
	var serviceList []ServiceInfo
	if json.Unmarshal(serviceRaw, &serviceList) == nil {
		for _, svc := range serviceList {
			brewServices = append(brewServices, BrewPackage{
				Name:   svc.Name,
				Status: svc.Status,
			})
		}
	}

	// 如果上面的 JSON 方式失败，fallback：从 serviceMap 的 key 构建
	if len(brewServices) == 0 && len(serviceMap) > 0 {
		for name, status := range serviceMap {
			brewServices = append(brewServices, BrewPackage{
				Name:   name,
				Status: status,
			})
		}
	}

	// 获取 Docker 容器
	dockerContainers, _ := parseDockerContainers()

	return map[string]interface{}{
		"brew_services":     brewServices,
		"docker_containers": dockerContainers,
	}
}
