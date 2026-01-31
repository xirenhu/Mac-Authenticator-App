import {createRouter, createMemoryHistory} from "vue-router";


const routes = [
    {
        path: '/',
        name: 'AccountList',
        component: () => import('../components/AccountList.vue')
    },
    {
        path: '/export/select',
        name: 'ExportAccountSelector',
        component: () => import('../components/ExportAccountSelector.vue')
    },
    {
        path: '/export/qr',
        name: 'ExportQRCode',
        component: () => import('../components/ExportQRCode.vue')
    },
    {
        path: '/lockScreen',
        name: 'LockScreen',
        component: () => import('../components/LockScreen.vue')
    },
    {
        path: '/StartupLock',
        name: 'StartupLock',
        component: () => import('../components/StartupLock.vue')
    },
    {
        path: '/Cropper',
        name: 'Cropper',
        component: () => import('../components/QrCropper.vue')
    }
]

const route = createRouter({
    history: createMemoryHistory(),
    routes
})

export default route