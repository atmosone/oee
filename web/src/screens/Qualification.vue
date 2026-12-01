<template>
    <v-container v-if="workshift" fluid>
        <v-row density="compact">
            <v-col cols="6" md="3" xl="3">
                <line-selector-widget v-model="state.lineId"
                :list="lines"
                @update:model-value="refreshTopology()"/>
            </v-col>
            <v-col cols="6" md="3" xl="3">
                <equipment-selector-widget v-model="state.equipmentId"
                :topology="topology"
                @update:model-value="onSelectEquipment()"/>
            </v-col>
            <v-col cols="6" md="3" xl="3">
                <current-workshift-widget :current-workshift="workshift"/>
            </v-col>
            <v-col  v-if="interval" cols="6" md="3" xl="3">
                <current-interval :interval="interval"/>
            </v-col>
        </v-row>
        <v-row v-if="state.equipmentId" density="compact">
            <v-col v-for="downtime in dowtimes" cols="6" md="6" xl="3">
                <qualification-widget :equipment-id="state.equipmentId" 
                :downtime="downtime" 
                @qualified="refreshDowntimes"/>
            </v-col>
        </v-row>
    </v-container>
    <v-sheet v-else class="w-100 h-100 d-flex align-center justify-center">
        <v-label>Нет активной смены</v-label>
    </v-sheet>
</template>

<script lang="ts">
import type { components } from '@/api';
import useAppStore from '@/store';
import CurrentWorkshiftWidget from '@/widgets/CurrentWorkshiftWidget.vue';
import EquipmentSelectorWidget from '@/components/EquipmentSelector.vue';
import LineSelectorWidget from '@/components/LineSelector.vue';
import QualificationWidget from '@/widgets/QualificationWidget.vue';
import TimelineWidget from '@/widgets/TimelineWidget.vue';
import { mapStores } from 'pinia';
import CurrentInterval from '@/components/CurrentInterval.vue';

export default {
    name: "Qualification",
    components: {
        LineSelectorWidget,
        EquipmentSelectorWidget,
        CurrentWorkshiftWidget,
        CurrentInterval,
        QualificationWidget,
        TimelineWidget,
    },
    data: () => ({
        state: {
            lineId: null as components['schemas']['LineID'] | null,
            equipmentId: null as components['schemas']['EquipmentID'] | null,
        },
        lines: [] as components['schemas']['LinesList'],
        topology: [] as components['schemas']['LineTopology'],
        workshift: null as components['schemas']['CurrentWorkshift'] | null,
        interval: null as components['schemas']['CurrentInterval'] | null,
        dowtimes: [] as components['schemas']['UnqualifiedDowntime'][],
        specifications: [] as components['schemas']['EquipmentSpecification'][],
        timeline: [] as components['schemas']['ApexchartsTimeline'][]
    }),
    computed: {...mapStores(useAppStore)},
    methods: {
        async currentWorkshift(): Promise<void> {
            const res = await this.appStore.api.GET('/workshifts/queries/current')
            if (!res.response.ok) return
            this.workshift = res.data ? res.data : null
        },
        async refreshLines(): Promise<void> {
            const res = await this.appStore.api.GET('/lines/queries/list')
            this.lines = res.data ? res.data : []
        },
        async refreshTopology(): Promise<void> {
            if (!this.state.lineId) return
            const res = await this.appStore.api.GET('/lines/queries/topology', {
                params: {query: {id: this.state.lineId}}
            })
            this.topology = res.data ? res.data : []
        }, 
        async refreshDowntimes(): Promise<void> {
            if (!this.workshift || !this.state.equipmentId) return
            const res = await this.appStore.api.GET('/intervals/queries/unqualified_downtimes', {
                params: {query: {equipmet_id: this.state.equipmentId, workshift_id: this.workshift.id}}
            })
            this.dowtimes = res.data ? res.data : []
        },
        async refreshTimeline(): Promise<void> {
            if (!this.workshift || !this.state.equipmentId) return
            const res = await this.appStore.api.GET('/intervals/queries/apexcharts_timeline', {
                params: {query: {equipment_id: this.state.equipmentId, workshift_id: this.workshift.id}}
            })
            this.timeline = res.data ? res.data : []
        },
        async currentInterval(): Promise<void> {
            if (!this.state.equipmentId) return
            const res = await this.appStore.api.GET(
                '/intervals/queries/current', 
                {params: { query: { equipment_id: this.state.equipmentId }}}
            )
            if (!res.response.ok) return
            this.interval = res.data ? res.data : null
        },
        onSelectEquipment() {
            this.currentInterval()
            this.refreshDowntimes()
            this.refreshTimeline()
        },
        onIntervalStartedEvent(event: MessageEvent): void {
            if (!this.state.equipmentId) return
            const data = JSON.parse(event.data) as components['schemas']['IntervalStartedEvent']
            if (data.equipment_id != this.state.equipmentId) return
            this.currentInterval()
        },
        onIntervalFinishedEvent(event: MessageEvent): void {
            if (!this.state.equipmentId) return
            const data = JSON.parse(event.data) as components['schemas']['IntervalStartedEvent']
            if (data.equipment_id != this.state.equipmentId) return
            this.currentInterval()
            this.refreshTimeline()
            if (data.category == 'downtime') {
                this.refreshDowntimes()
            }
        },
    },
    mounted() {
        this.currentWorkshift()
        this.refreshLines() 
    }
}
</script>