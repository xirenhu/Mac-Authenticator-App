import { defineStore } from 'pinia'

export const useExportStore = defineStore('export', {
    state: () => ({
        allAccounts: [],
        selectedAccounts: []
    }),
    actions: {
        setAllAccounts(accounts) {
            this.allAccounts = accounts
        },
        setSelectedAccounts(accounts) {
            this.selectedAccounts = accounts
        },
        clearSelectedAccounts() {
            this.allAccounts = []
            this.setSelectedAccounts = []
        }
    }
})