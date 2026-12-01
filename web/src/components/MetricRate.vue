<template>
    <v-chip density="compact" :title="title" :color="color">{{component}}: {{ percentage.toFixed(0) }}%</v-chip>
</template>

<script lang="ts">
export type MetricType = 'availability' | 'performance' | 'quality'

import type { PropType } from 'vue';
export default {
    name: "MetricRate",
    props: {
        metric: {type: String as PropType<MetricType>, required: true},
        rate: {type: Number as PropType<number>, default: () => 0}
    },
    computed: {
        component(): string {
            switch (this.metric) {
                case 'availability': return 'A'
                case 'performance': return 'P'
                case 'quality': return 'Q'
            }
        },
        title(): string {
            switch (this.metric) {
                case 'availability': return 'Доступность'
                case 'performance': return 'Производительность'
                case 'quality': return 'Качество'
            }
        },
        percentage(): number {return (this.rate * 100)},
        color(): string {
            if (this.percentage < 50) return 'error'
            if (this.percentage > 90) return 'success'
            return 'warning'
        }
    }
}
</script>