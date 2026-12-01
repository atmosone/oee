import type { components } from "@/api"
import useAppStore from "@/store"
import { computed, onMounted, onUnmounted, shallowRef } from "vue"
import { useRoute } from "vuetify/lib/composables/router.mjs"

export const useCurrentInterval = (
    equipmentID: components[]['']
) => {
    const route = useRoute()
    const {api, sse} = useAppStore()
    const equipmentId = computed(() => route.value?.params['equipment_id'] as components['schemas']['EquipmentID'])
    const interval = shallowRef<components['schemas']['CurrentInterval'] | null>(null)

    const refresh = async (): Promise<void> => {
        const res = await api.GET('/intervals/queries/current', {
            params: {query: {equipment_id: equipmentId.value}}
        })
        if (!res.response.ok) {
            interval.value = null
            return
        }
        interval.value = res.data ? res.data : null
    }
    
    onMounted(() => {})
    onUnmounted(()=> {})
    
}