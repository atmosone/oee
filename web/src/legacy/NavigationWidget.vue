<template>
    <v-navigation-drawer order="-1">
        <v-list nav>
            <v-list-item to="/" prepend-icon="mdi-home" color="primary">Главная</v-list-item>
            <v-list-item to="/analytics" prepend-icon="mdi-graph" color="primary">Аналитика</v-list-item>
            <v-list-item to="/qualification" prepend-icon="mdi-graph" color="primary">Квалификация</v-list-item>
        </v-list>
    </v-navigation-drawer>
</template>

<script lang="ts">
import type { components } from '@/api';
import useAppStore from '@/store';
import { mapStores } from 'pinia';

export default {
    name: "NavigationWidget",
    data: () => ({
        lines: [] as components['schemas']['LinesList'],
    }),
    computed: {
        ...mapStores(useAppStore)
    },
    methods: {
        async refreshLines(): Promise<void> {
            const res = await this.appStore.api.GET('/lines/queries/list')
            this.lines = res.data ? res.data : []
        },
    },
    mounted() {
        this.refreshLines()
    }
}
</script>