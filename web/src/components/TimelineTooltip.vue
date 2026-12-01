<template>
    <v-card rounded="lg" elevation="4" class="border" density="compact">
        <v-card-item>
           <v-card-title :class="`text-headline-medium font-weight-bold text-${color}`">{{ title }}</v-card-title>
           <v-card-subtitle>{{ bar.x }}</v-card-subtitle>
           <v-card-subtitle>{{ subtitle }}</v-card-subtitle>
            <template #append>
                <v-timeline direction="vertical" :line-color="color"  truncate-line="both" class="pl-4" density="compact">
                    <v-timeline-item :dot-color="color" side="start" size="16">
                        <v-chip :color="color" variant="flat">{{ startedAt }}</v-chip>
                    </v-timeline-item>
                    <v-timeline-item :dot-color="color" side="start" size="16">
                        <v-chip :color="color" variant="flat">{{ finishedAt }}</v-chip>
                    </v-timeline-item>
                </v-timeline>
            </template>
        </v-card-item>
    </v-card>
</template>

<script lang="ts">
import type { components } from '@/api';
import type { PropType } from 'vue';

export default {
    name: "TimelineToltip",
    props: {
        name: {
            type: String as PropType<components['schemas']['ApexchartsTimeline']['name']>,
            required: true,
        },
        bar: {
            type: Object as PropType<components['schemas']['ApexchartsTimelineBar']>,
            required: true
        }
    },
    computed: {
        title(): string {
            switch (this.name) {
                case 'downtime': return 'Простой'
                case 'worktime': return 'В работе'
            }
        },
        subtitle(): string {
            return this.bar.duration.
            replace("h", "ч ").
            replace("m", "м ").
            replace("s", "с")
        },
        color(): string {
            switch (this.name) {
                case 'downtime':
                    return 'error'
                case 'worktime':
                    return 'success'
            }
        },
        startedAt(): string {
            return new Date(this.bar.y[0] as number).toLocaleTimeString('ru-RU')
        },
        finishedAt(): string {
            return new Date(this.bar.y[1] as number).toLocaleTimeString('ru-RU')
        },
    }
}
</script>