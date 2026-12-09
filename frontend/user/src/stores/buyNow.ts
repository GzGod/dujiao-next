import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { CartItem } from './cart'

export const useBuyNowStore = defineStore('buyNow', () => {
    const items = ref<CartItem[]>([])
    const item = computed(() => items.value[0] ?? null)

    const hasItem = computed(() => item.value !== null)

    const setItem = (newItem: CartItem) => {
        items.value = [{ ...newItem }]
    }

    const clear = () => {
        items.value = []
    }

    return {
        items,
        setItems: (rows: CartItem[]) => { items.value = rows },
        item,
        hasItem,
        setItem,
        clear,
    }
})
