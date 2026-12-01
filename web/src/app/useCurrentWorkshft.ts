import type { components } from "@/api";
import useAppStore from "@/store";
import { onMounted, onUnmounted, shallowRef } from "vue";

export const useCurrentWorkshift = () => {
    const {api, sse} = useAppStore()
    const workshift = shallowRef<components['schemas']['CurrentWorkshift'] | null>(null)
    const refresh = async (): Promise<void> => {
        const res = await api.GET('/workshifts/queries/current')
        if (!res.response.ok) {
            workshift.value = null
            return
        }
        workshift.value = res.data ? res.data : null
    }
    const onWorkshiftStarted = (event: MessageEvent) => {
        refresh()
    }
    const onWorkshiftFinished = (event: MessageEvent) => {
        workshift.value = null
    }
    onUnmounted(() => {
        sse.removeEventListener('workshift_started', onWorkshiftStarted)
        sse.removeEventListener('workshift_finished', onWorkshiftFinished)
    })
    onMounted( () => {
        refresh()
        sse.addEventListener('workshift_started', onWorkshiftStarted)
        sse.addEventListener('workshift_finished', onWorkshiftFinished)
    })
    return { workshift }
}