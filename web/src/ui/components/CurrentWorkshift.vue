<template>
    <v-card>
        <v-card-item>
            <v-card-title>{{ title }}</v-card-title>
            <v-card-subtitle>{{ subtitle }}</v-card-subtitle>
        </v-card-item>
    </v-card>
</template>

<script lang="ts">
import { useCurrentWorkshift } from '@/app/useCurrentWorkshft';

export default {
    name: "CurrentWorkshift",
    setup() {
        const { workshift } = useCurrentWorkshift()
        return { workshift }
    },
    computed: {
        title(): string {
            return this.workshift ? 
            this.workshift.name : 
            "Нет текущей смены"
        },
        subtitle(): string {
            return this.workshift ? 
            new Date(this.workshift.started_at).toLocaleString('ru-RU') :
            '-'
        }
    }
}
</script>