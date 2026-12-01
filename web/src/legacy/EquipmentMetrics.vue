<template>
    <v-card density="compact" rounded="lg">
        <v-card-item>
            <v-card-title class="text-body-large font-weight-bold">{{ metrics.name }}</v-card-title>
            <v-card-subtitle class="text-caption text-grey">{{ metrics.category }}</v-card-subtitle>
            <metric-rate class="mr-2" metric="availability" :rate="metrics.availability"/>
            <metric-rate class="mr-2" metric="performance" :rate="metrics.performance"/>
            <metric-rate metric="quality" :rate="metrics.quality"/>
            <template #append>
                <v-progress-circular :model-value="percentage" :color="color" size="70" width="10">
                    {{ percentage.toFixed(0) }}%
                </v-progress-circular>
            </template>
        </v-card-item>
    </v-card>
</template>

<script lang="ts">
import MetricRate from '@/components/MetricRate.vue'
import type { PropType } from 'vue'

export interface EquipmentMetrics {
    name: string
    category: string
    availability: number
    performance: number
    quality: number
    oee: number
}

export default {
    name: "EquipmentMetrics",
    props: {
        metrics: {type: Object as PropType<EquipmentMetrics>, required: true},
    },
    components: {
        MetricRate
    },
    computed: {
        percentage(): number {return this.metrics.oee * 100},
        oee(): string {return (this.metrics.oee* 100).toFixed(0)},
        color(): string {
            if (this.percentage < 50) return 'error'
            if (this.percentage > 90) return 'success'
            return 'warning'
        }
    },
}
</script>