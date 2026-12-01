import { defineStore } from "pinia";
import type { paths } from "./api";
import createClient from 'openapi-fetch'

const useAppStore = defineStore('app', {
    state: () => ({
        api: createClient<paths>({baseUrl: "/oee/api"}),
        sse: new EventSource("/oee/api/events")
    }),
    actions: {
        async currentWorkshift(): Promise<void> {
            
        }
    }
})

export default useAppStore;