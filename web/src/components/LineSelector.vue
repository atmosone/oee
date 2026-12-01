<template>
    <v-select :items="list"
    @update:model-value="updated"
    class="font-weight-bold"
    item-title="name"
    item-value="id"
    color="primary"
    variant="solo"
    rounded="lg"
    label="Линия"
    clearable
    no-data-text="Нет линий"
    hide-details
    />
</template>

<script lang="ts">
import type { components } from '@/api';
import type { PropType } from 'vue';

export default {
    name: "LineSelector",
    props: {
        list: {
            type: Array as PropType<components['schemas']['LinesList']>,
            default: () => new Array<components['schemas']['LinesList']>()
        }
    },
    emits: {
        select: (event: components['schemas']['LineID']) => event,
    },
    methods: {
        updated(value: components['schemas']['LineID'] | null) {
            if (!value) return
            this.$emit("select", value)
        }
    }
}
</script>