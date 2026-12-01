<template>
    <v-card rounded="lg">
        <v-card-item class="border-b">
            <v-card-title>Причина</v-card-title>
        </v-card-item>
        <v-card-text class="pa-4 border-b">
            <v-select v-model="reasonId"
            :items="reasons"
            item-title="description"
            item-value="id"
            label="Причина"
            no-data-text="Нет доступных причин"/>
            <v-textarea v-model="comment"
            label="Комментарий"
            rows="1"/>
        </v-card-text>
        <v-card-actions class="pa-0">
            <v-btn @click="submit"
            :disabled="disabled"
            class="font-weight-bold text-body-large"
            text="Подтвердить"
            variant="tonal"
            height="52"
            rounded="0"
            block/>
        </v-card-actions>
    </v-card>
</template>

<script lang="ts">
import type { components } from '@/api';
import type { PropType } from 'vue';

export default {
    name: "QualificationForm",
    props: {
        downtimeId: {
            type: String as PropType<components['schemas']['IntervalID']>,
            required: true,
        },
        reasons: {
            type: Array as PropType<Array<components['schemas']['EquipmentSpecification']>>,
            default: () => new Array<components['schemas']['EquipmentSpecification']>,
        },
    },
    emits: {
        submit: (event: components['schemas']['QualifyDowntimeCommand']) => event,
    },
    data: () => ({
        reasonId: null as components['schemas']['SpecificationID'] | null,
        comment: null as components['schemas']['QualificationComment'] | null
    }),
    computed: {
        disabled(): boolean { return !this.reasonId }
    },
    methods: {
        submit(): void {
            if (!this.reasonId) return
            this.$emit('submit', {
                downtime_id: this.downtimeId,
                specification_id: this.reasonId,
                comment: this.comment ? this.comment : ''
            })
        }
    }
}
</script>