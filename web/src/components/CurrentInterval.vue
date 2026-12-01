<template>
    <v-card :color="color" rounded="lg" elevation="10">
        <v-card-item>
            <v-card-title class="font-weight-bold">{{ status }}</v-card-title>
            <v-card-subtitle>
                <v-icon icon="mdi-ray-start"/>{{ startedAt }}
            </v-card-subtitle>
        </v-card-item>
    </v-card>
</template>

<script lang="ts">
import type { components } from '@/api';
import type { PropType } from 'vue';

export default {
    name: "CurrentInterval",
    props: {
        interval: {
            type: Object as PropType<components['schemas']['CurrentInterval']>,
            required: true
        }
    },
    computed: {
        status(): string {
            switch (this.interval.category) {
                case 'downtime': return 'Простой'
                case 'worktime': return 'В работе'
            }
        },
        color(): string {
            switch (this.interval.category) {
                case 'downtime': return 'error'
                case 'worktime': return 'success'
            }
        },
        startedAt(): string {
            return new Date(this.interval.started_at).toLocaleString('ru-RU')
        }
    }
}
</script>