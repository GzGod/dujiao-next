const labels: Record<string, string> = {
  pending_pay: '待付款', pending: '待办理', processing: '办理中', completed: '已完成',
  failed: '办理失败', canceled: '已取消', refunded: '已退款',
}
export const upgradeStatus = (status: string) => labels[status] || status || '待更新'
