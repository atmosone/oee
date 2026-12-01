<template>
    <v-select :items="items"
    class="font-weight-bold"
    variant="solo"
    rounded="lg"
    label="Смена"
    clearable
    no-data-text="Нет смен"
    hide-details>
        <template #item="{props, item}">
            <v-list-item v-bind="props" :subtitle="item.subtitle"/>
        </template>
    </v-select>
</template>

<script lang="ts">
import type { components } from '@/api';
import type { PropType } from 'vue';

export default {
    name: "WorkshiftSelector",
    props: {
        list: {
            type: Array as PropType<components['schemas']['WorkshiftsList']>,
            default: () => new Array<components['schemas']['WorkshiftsList']>(),
        },
    },
    computed: {
        items() { return this.list.map(item => ({
            value: item.id,
            title: `${new Date(item.started_at).toLocaleString('ru-RU')} - ${new Date(item.finished_at).toLocaleString('ru-RU')}`,
            subtitle: item.name
        }))}
    },
}
</script>