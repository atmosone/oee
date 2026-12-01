<template>
    <v-card rounded="lg">
        <v-card-item class="pe-0">
            <template #prepend>
                <v-icon color="error" size="30" class="mr-2">mdi-alert-outline</v-icon>
            </template>
            <v-card-title class="text-headline-small font-weight-bold">{{ duration }}</v-card-title>
            <v-card-subtitle>Простой</v-card-subtitle>
            <template #append>
                <v-timeline direction="vertical" line-color="error"  truncate-line="both">
                    <v-timeline-item dot-color="error" side="start" size="16">
                        <v-chip title="Время начала простоя" color="error" variant="flat">{{ startedAt }}</v-chip>
                    </v-timeline-item>
                    <v-timeline-item dot-color="error" side="start" size="16">
                        <v-chip title="Время конца простоя" color="error" variant="flat">{{ finishedAt }}</v-chip>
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
    name: "UnqualifiedDowntime",
    props: {
        downtime: {
            type: Object as PropType<components['schemas']['UnqualifiedDowntime']>,
            required: true
        }
    },
    computed: {
        duration(): string {
            return this.downtime.duration.
            replace("h", "ч ").
            replace("m", "м ").
            replace("s", "с")
        },
        startedAt(): string { 
            return new Date(this.downtime.started_at).toLocaleTimeString('ru-RU')
        },
        finishedAt(): string { 
            return new Date(this.downtime.finished_at).toLocaleTimeString('ru-RU')
        },
    }
}
</script>