import { createRouter, createWebHistory } from 'vue-router'
import NetworkConfig from '../views/NetworkConfig.vue'
import WifiSelect from '../views/WifiSelect.vue'
import WifiPassword from '../views/WifiPassword.vue'
import DeviceSearch from '../views/DeviceSearch.vue'
import DeviceSelect from '../views/DeviceSelect.vue'
import Configuring from '../views/Configuring.vue'
import ConfigSuccess from '../views/ConfigSuccess.vue'

const routes = [
  {
    path: '/',
    redirect: '/network-config'
  },
  {
    path: '/network-config',
    name: 'NetworkConfig',
    component: NetworkConfig
  },
  {
    path: '/wifi-select',
    name: 'WifiSelect',
    component: WifiSelect
  },
  {
    path: '/wifi-password',
    name: 'WifiPassword',
    component: WifiPassword
  },
  {
    path: '/device-search',
    name: 'DeviceSearch',
    component: DeviceSearch
  },
  {
    path: '/device-select',
    name: 'DeviceSelect',
    component: DeviceSelect
  },
  {
    path: '/configuring',
    name: 'Configuring',
    component: Configuring
  },
  {
    path: '/config-success',
    name: 'ConfigSuccess',
    component: ConfigSuccess
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router

