<template>
   <v-card rounded="lg" density="compact" class="pa-0">
        <v-card-text class="pa-0">
            <apexchart
             type="rangeBar"
             :options="options"
             :series="series"
             width="100%"
             height="100%"/>
        </v-card-text>
   </v-card>
</template>

<style>
.apexcharts-tooltip {
    background: transparent !important;
    border: none !important;
    box-shadow: none !important;
}
</style>

<script lang="ts">
import type { components } from '@/api';
import type { ApexChart, ApexFill, ApexGrid, ApexLegend, ApexOptions, ApexPlotOptions, ApexTooltip, ApexXAxis, ApexYAxis } from 'apexcharts';
import { createVNode, getCurrentInstance, render, type PropType } from 'vue';
import VueApexCharts from 'vue3-apexcharts';
import ruLocale from 'apexcharts/dist/locales/ru.json'
import TimelineTooltip from '@/components/TimelineTooltip.vue';

export default {
    name: "TimelineWidget",
    components: {
        apexchart: VueApexCharts,
    },
    props: {
        series: {
            type: Array as PropType<Array<components['schemas']['ApexchartsTimeline']>>,
            default: () => new Array<components['schemas']['ApexchartsTimeline']>(),
        },
    },
    computed: {
        instance() {
            return getCurrentInstance()
        },
        chart(): ApexChart { return {
            id: "timeline",
            type: 'rangeBar',
            locales: [ruLocale],
            defaultLocale: 'ru',
            toolbar: {
                show: false,
            },
        }},
        plotOptions(): ApexPlotOptions { return {
            bar: {
                horizontal: true, 
                barHeight: '95%', 
                rangeBarGroupRows: true, 
                borderRadius: 4
            }
        }},
        tooltip(): ApexTooltip { return {
            enabled: true,
            custom: (opts) => {
                const serie = opts?.w?.config?.series?.[opts.seriesIndex];
                if (!serie || typeof serie !== 'object' || !('data' in serie)) return ''
                const bar = serie.data[opts.dataPointIndex] as components['schemas']['ApexchartsTimelineBar']
                const node = createVNode(TimelineTooltip, {
                    name: serie.name,
                    bar: bar
                });
                node.appContext = this.$.appContext
               const tooltip = document.createElement('div')
               render(node, tooltip)
               const html = tooltip.innerHTML
               render(null, tooltip)
               return html
            },
        }},
        xaxis(): ApexXAxis { 
            return {type: 'datetime', labels: {
                style: {colors: '#ffffff',cssClass: 'text-body-small'}, 
                datetimeUTC: false,
                datetimeFormatter: {hour: 'HH:mm', minute: 'HH:mm:ss'}
            }
        }},
        yaxis(): ApexYAxis { return {show: true, labels: {show: true, style: {colors: "#fff"}}}},
        fill(): ApexFill { return {type: 'solid',}},
        grid(): ApexGrid { return {xaxis: {lines: {show: true}}, yaxis: {lines: {show: false}}}},
        legend(): ApexLegend { return {show: false}},
        colors(): string[] {return ['rgb(207 102 121)', 'rgb(76 175 80)']},
        options(): ApexOptions {
            return {
            chart: this.chart,
            plotOptions: this.plotOptions,
            tooltip: this.tooltip,
            xaxis: this.xaxis,
            yaxis: this.yaxis,
            fill: this.fill,
            grid: this.grid,
            legend: this.legend,
            dataLabels: {enabled: true, formatter: (val, opts) => {
                const serie = opts?.w?.config?.series?.[opts.seriesIndex];
                if (!serie || typeof serie !== 'object' || !('data' in serie)) return ''
                const data = serie.data as components['schemas']['ApexchartsTimelineBar'][]
                const bar = data[opts.dataPointIndex] as components['schemas']['ApexchartsTimelineBar']
                return bar.duration.
                replace("h", "ч ").
                replace("m", "м ").
                replace("s", "с")
            }},
            colors: this.colors
        }},
    },
    methods: {}
}
</script>