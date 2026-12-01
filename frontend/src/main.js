import {createApp} from 'vue'
import App from './App.vue'
import './style.css';
import BaseIcon from './components/BaseIcon.vue'

const app = createApp(App)
app.component('BaseIcon', BaseIcon)
app.mount('#app')
