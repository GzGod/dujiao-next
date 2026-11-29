import { userApi } from './client'

export interface PartnerGuide {
    messages: Record<string, Record<string, any>>
    signature: string
    nodeSample: string
    customerSample: string
    callbackExample: string
    orderStatuses: string[]
    errorCodes: { http: number; code: string }[]
    authHeaders: { name: string; desc: string }[]
    endpoints: { id: string; method: string; path: string; response: string; request?: string; params?: string[]; notes?: string[] }[]
}

export const apiCredentialAPI = {
    getMy: () => userApi.get('/api-credential'),
    docs: () => userApi.get('/api-credential/docs'),
    apply: (reason: string) => userApi.post('/api-credential/apply', { reason }),
    regenerate: () => userApi.post('/api-credential/regenerate'),
    updateStatus: (data: { is_active: boolean }) => userApi.put('/api-credential/status', data),
}
