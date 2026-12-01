<template>
    <v-dialog v-model="opened" @after-enter="fetchSpecifications" width="400">
        <template #activator="{props}">
            <unqualified-downtime v-bind="props" :downtime="downtime"/>
        </template>
        <unqualified-downtime class="mb-1" :downtime="downtime"/>
        <qualification-form :downtime-id="downtime.id" :reasons="specifications" @submit="qualifyDowntime"/>
    </v-dialog>
</template>

<script lang="ts">
import type { components } from '@/api';
import QualificationForm from '@/components/QualificationForm.vue';
import UnqualifiedDowntime from '@/components/UnqualifiedDowntime.vue';
import useAppStore from '@/store';
import { mapStores } from 'pinia';
import type { PropType } from 'vue';

export default {
    name: "QualificationWidget",
    components: {
        UnqualifiedDowntime,
        QualificationForm,
    },
    emits: {
        qualified: (event: void) => event,
    },
    props: {
        equipmentId: {
            type: String as PropType<components['schemas']['EquipmentID']>,
            required: true
        },
        downtime: {
            type: Object as PropType<components['schemas']['UnqualifiedDowntime']>,
            required: true
        }
    },
    data: () => ({
        opened: false,
        specifications: [] as Array<components['schemas']['EquipmentSpecification']>,
    }),
    computed: {
        ...mapStores(useAppStore)
    },
    methods: {
        async fetchSpecifications(): Promise<void> {
            const res = await this.appStore.api.GET(
                '/specifications/queries/equipment_specifications', 
                {params: {query: {equipment_id: this.equipmentId}}}
            )
            this.specifications = res.data ? res.data : []
        },
        async qualifyDowntime(command: components['schemas']['QualifyDowntimeCommand']): Promise<void> {
            const res = await this.appStore.api.POST(
                '/qualification/commands/qualify', 
                {body: command}
            )
            if (!res.response.ok) return
            this.$emit('qualified')
            this.opened = false
        },
        onQualificationRuleCreated(event: MessageEvent): void {
            const data = JSON.parse(event.data) as components['schemas']['QualificationRuleCreatedEvent']
            if (data.equipment_id != this.equipmentId) return
            this.fetchSpecifications()
        },
        onQualificationRuleRemoved(event: MessageEvent): void {
            const data = JSON.parse(event.data) as components['schemas']['QualificationRuleRemovedEvent']
            if (data.equipment_id != this.equipmentId) return
            this.fetchSpecifications()
        }
    },
    mounted() {
        this.appStore.sse.addEventListener(
            <components['schemas']['EventType']>'qualification_rule_created',
            this.onQualificationRuleCreated
        )
        this.appStore.sse.addEventListener(
            <components['schemas']['EventType']>'qualification_rule_removed', 
            this.onQualificationRuleRemoved
        )
    },
    unmounted() {
        this.appStore.sse.removeEventListener(
            <components['schemas']['EventType']>'qualification_rule_created',
            this.onQualificationRuleCreated
        )
        this.appStore.sse.removeEventListener(
            <components['schemas']['EventType']>'qualification_rule_removed', 
            this.onQualificationRuleRemoved
        )
    }
}
</script>