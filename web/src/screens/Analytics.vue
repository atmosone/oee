<template>
    <v-container fluid>
        <v-row density="compact">
            <v-col cols="12">
                <h1 class="text-display-medium font-weight-black">Аналитика</h1>
            </v-col>
        </v-row>
        <v-row density="compact">
            <v-col cols="6" md="4" xl="4">
                <line-selector v-model="state.lineId"
                @update:model-value="loadReport"
                :list="lines"/>
            </v-col>
            <v-col cols="6" md="4" xl="4">
                <v-date-input class="font-weight-bold" 
                label="Период" 
                variant="solo"
                prepend-icon=""
                multiple="range"
                input-format="dd.mm.yyy"
                v-model="state.range"
                hide-details
                @update:model-value="refreshWorkshifts"/>
            </v-col>
            <v-col cols="6" md="4" xl="4">
                <workshift-selector v-model="state.workshiftId" :list="workshiftsList" @update:model-value="loadReport"/>
            </v-col>
        </v-row>
        <v-row v-if="metrics.length > 0" density="compact">
            <v-col v-for="metric in metrics" cols="12" md="3" xl="3">
                <equipment-metrics :metrics="metric"/>
            </v-col>
        </v-row>
        <v-row v-if="timeline">
            <v-col cols="12">
                <vis-timeline :groups="timeline.groups" :items="timeline.items" :min="timeline.min" :max="timeline.max"/>
            </v-col>
        </v-row>
    </v-container>
</template>

<script lang="ts">
import type { components } from '@/api';
import LineSelector from '@/components/LineSelector.vue';
import WorkshiftSelector from '@/components/WorkshiftSelector.vue';
import useAppStore from '@/store';
import EquipmentMetrics from '@/widgets/EquipmentMetrics.vue';
import TimelineWidget from '@/widgets/TimelineWidget.vue';
import VisTimeline from '@/widgets/VisTimeline.vue';
import { mapStores } from 'pinia';

export default{
    name: "Analytics",
    components: {
        LineSelector,
        TimelineWidget,
        EquipmentMetrics,
        WorkshiftSelector,
        VisTimeline
    },
    data: () => ({
        state: {
            range: [] as Date[],
            lineId: null as components['schemas']['LineID'] | null,
            workshiftId: null as components['schemas']['WorkshiftID'] | null,
        },
        lines: [] as components['schemas']['LinesList'],
        workshifts: [] as components['schemas']['WorkshiftsList'],
        metrics: [] as components['schemas']['LineMetrics'],
        timeline: null as components['schemas']['Timeline'] | null,
    }),
    computed: {
        ...mapStores(useAppStore),
        workshiftsList() { return Array.from(this.workshifts.values())},
        start(): Date | undefined {return this.state.range[0]},
        end(): Date | undefined {return this.state.range[1]},
    },
    methods: {
        async refreshLines(): Promise<void> {
            const res = await this.appStore.api.GET('/lines/queries/list')
            this.lines = res.data ? res.data : []
        },
        async refreshWorkshifts(): Promise<void> {
            if (!this.start || !this.end) return
            const res = await this.appStore.api.GET('/workshifts/queries/list', {
                params: {query: {start: this.start.toISOString(), end: this.end.toISOString()}}
            })
            this.workshifts = res.data ? res.data : []
        },
        async refreshMetrics(): Promise<void> {
            if (!this.state.lineId || !this.state.workshiftId) return
            const res = await this.appStore.api.GET('/lines/queries/metrics', {
                params: {query: {line_id: this.state.lineId, workshift_id: this.state.workshiftId}}
            })
            this.metrics = res.data ? res.data : []
        },
        async refreshTimeline(): Promise<void> {
            if (!this.state.workshiftId || !this.state.lineId) return
            const res = await this.appStore.api.GET('/intervals/queries/workshift_timeline', {
                params: {query: {workshift_id: this.state.workshiftId, line_id: this.state.lineId}}
            })
            this.timeline = res.data ? res.data : null
        },
        loadReport() {
            this.refreshMetrics()
            this.refreshTimeline()
        }
    },
    mounted() {
        this.refreshLines()
    }
}
</script>