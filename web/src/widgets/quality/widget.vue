<template>
    <v-card>
        <v-card-item>
            <v-card-title>{{ percentage.toFixed(0) }}%</v-card-title>
            <v-card-subtitle>Качество</v-card-subtitle>
            <template #append>
                <v-progress-circular :model-value="percentage"/>
            </template>
        </v-card-item>
    </v-card>
</template>

<script lang="ts">
import type { PropType } from 'vue';
import type { components, paths } from './openapi/openapi';
import createClient from 'openapi-fetch';
const client = createClient<paths>({baseUrl: "/oee/api"})
export default {
    name: "QualityMetricsWidget",
    props: {
        workshiftId: {
            type: String as PropType<components['schemas']['QualityMetrics']['workshift_id']>,
            required: true,
        },
        equipmentId: {
            type: String as PropType<components['schemas']['QualityMetrics']['equipment_id']>,
            required: true,
        },
    },
    data: () => ({
        metrics: null as components['schemas']['QualityMetrics'] | null,
    }),
    computed: {
        percentage(): number { return this.metrics ? this.metrics.quality * 100 : 0 },
    },
    methods: {
        async refresh(): Promise<void> {
            const res = await client.GET('/queries/quality_metrics', {
                params: {query: {workshift_id: this.workshiftId, equipment_id: this.equipmentId}}
            })
            this.metrics = res.data ? res.data : null
        }
    },
    mounted() { this.refresh() }
}
</script>