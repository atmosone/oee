<template>
    <v-card rounded="lg">
        <v-card-item>
            <v-card-title class="font-weight-bold">{{ currentWorkshift.name }}</v-card-title>
            <v-card-subtitle>{{ startedAt}}</v-card-subtitle>
        </v-card-item>
    </v-card>
</template>

<script lang="ts">
import type { components } from '@/api';
import type { PropType } from 'vue';

export default{
    name: "CurrentWorkshiftWidget",
    props: {
        currentWorkshift: {
            type: Object as PropType<components['schemas']['CurrentWorkshift']>,
            required: true
        },
    },
    computed: {
        startedAt(): string {
            return new Date(this.currentWorkshift.started_at).toLocaleString('ru-RU')
        }
    }
}
</script>