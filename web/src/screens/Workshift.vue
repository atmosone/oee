<template>
    <v-container v-if="workshift">
        <v-row>
            <v-col cols="12">
                <h1 class="text-display-medium font-weight-black">Equipment</h1>
            </v-col>
        </v-row>
        <v-row>
            <v-col cols="6" v-if="interval">
                <current-interval :interval="interval"/>
            </v-col>
            <v-col cols="6">
                <current-workshift-widget :current-workshift="workshift"/>
            </v-col>
        </v-row>
        <v-row>
            <v-col cols="12">
                <timeline-widget :series="timeline" height="160"/>
            </v-col>
        </v-row>
        <v-row density="compact">
            <v-col v-for="downtime in downtimes" cols="12" md="4" xl="3">
                <qualification-widget 
                :equipment-id="equipmentId" 
                :downtime="downtime"/>
            </v-col>
        </v-row>
    </v-container>
</template>

<script lang="ts">
import type { components } from '@/api';
import CurrentInterval from '@/components/CurrentInterval.vue';

import useAppStore from '@/store';
import CurrentWorkshiftWidget from '@/widgets/CurrentWorkshiftWidget.vue';
import QualificationWidget from '@/widgets/QualificationWidget.vue';
import TimelineWidget from '@/widgets/TimelineWidget.vue';
import { mapStores } from 'pinia';

export default {
    name: "Workshift",
    components: {
        CurrentInterval,
        CurrentWorkshiftWidget,
        QualificationWidget,        
        TimelineWidget,
    },
    data: () => ({
        workshift: null as components['schemas']['CurrentWorkshift'] | null,
        interval: null as components['schemas']['CurrentInterval'] | null,
        downtimes: [] as components['schemas']['UnqualifiedDowntime'][],
        timeline: [] as components['schemas']['ApexchartsTimeline'][],
    }),
    computed: {
        ...mapStores(useAppStore),
        equipmentId(): components['schemas']['EquipmentID'] {
            return this.$route.params['equipment_id'] as components['schemas']['EquipmentID']
        }
    },
    methods: {
        async refreshWorkshift(): Promise<void> {
            const res = await this.appStore.api.GET('/workshifts/queries/current')
            if (!res.response.ok) return
            this.workshift = res.data ? res.data : null
        },
        async refreshInterval(): Promise<void> {
            const res = await this.appStore.api.GET('/intervals/queries/current', {
                params: {query: {equipment_id: this.equipmentId}}
            })
            if (!res.response.ok) return
            this.interval = res.data ? res.data : null
        },
        async refreshDowntimes(): Promise<void> {
            if (!this.workshift) return
            const res = await this.appStore.api.GET('/intervals/queries/unqualified_downtimes', {
                params: {query: {equipmet_id: this.equipmentId, workshift_id: this.workshift.id}}
            })
            if (!res.response.ok) return
            this.downtimes = res.data ? res.data : []
        },
        async refreshTimeline(): Promise<void> {
            if (!this.workshift) return
            const res = await this.appStore.api.GET('/intervals/queries/apexcharts_timeline', {
                params: {query: {equipment_id: this.equipmentId, workshift_id: this.workshift.id}}
            })
            if (!res.response.ok) return
            this.timeline = res.data ? res.data : []
        },
        onIntervalStarted(event: MessageEvent): void {
            const data = JSON.parse(event.data) as components['schemas']['IntervalStartedEvent']
            if (data.equipment_id != this.equipmentId) return
            this.refreshTimeline()
            this.refreshInterval()
        },
        onIntervalFinished(event: MessageEvent): void {
            const data = JSON.parse(event.data) as components['schemas']['IntervalFinishedAt']
            if (data.equipment_id != this.equipmentId) return
            this.refreshTimeline()
            this.interval = null
            if (data.category != 'downtime') return
            this.refreshDowntimes()
        },
        async onWorkshiftStarted(event: MessageEvent): Promise<void> {
            this.refreshWorkshift()
            this.refreshDowntimes()
        },
        onWorkshiftFinished(event: MessageEvent): void {
            this.workshift =  null
        },
    },
    async mounted() {
        this.appStore.sse.addEventListener(
            "interval_started", 
            this.onIntervalStarted
        )
        this.appStore.sse.addEventListener(
            "interval_finished", 
            this.onIntervalFinished
        )
        this.appStore.sse.addEventListener(
            <components['schemas']['EventType']>'workshift_started', 
            this.onWorkshiftStarted
        )
        this.appStore.sse.addEventListener(
            <components['schemas']['EventType']>'workshift_finished', 
            this.onWorkshiftFinished
        )
        await this.refreshWorkshift()
        await this.refreshInterval()
        await this.refreshDowntimes()
        await this.refreshTimeline()
    },
    async unmounted() {
        this.appStore.sse.removeEventListener(
            <components['schemas']['EventType']>'workshift_started', 
            this.onWorkshiftStarted
        )
        this.appStore.sse.removeEventListener(
            <components['schemas']['EventType']>'workshift_finished', 
            this.onWorkshiftFinished
        )
        this.appStore.sse.removeEventListener(
            "interval_started", 
            this.onIntervalStarted
        )
        this.appStore.sse.removeEventListener(
            "interval_finished", 
            this.onIntervalFinished
        )
    }
}
</script>