<template>
    <v-select :items="topology"
    @update:model-value="updated"
    class="font-weight-bold"
    item-title="name"
    item-value="id"
    color="primary"
    variant="solo"
    rounded="lg"
    label="Оборудование"
    clearable
    no-data-text="Нет оборудования"
    hide-details
    />
</template>

<script lang="ts">
import type { components } from '@/api';
import type { PropType } from 'vue';

export default {
    name: "EquipmentSelector",
    props: {
        topology: {
            type: Array as PropType<components['schemas']['LineTopology']>,
            default: () => new Array<components['schemas']['LineTopology']>(),
        },
    },
    emits: { select: (event: components['schemas']['EquipmentID']) => event },
    methods: {
        updated(value: components['schemas']['EquipmentID'] | null) {
            if (!value) return
            this.$emit("select", value)
        }
    }
}
</script>