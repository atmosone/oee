<template>
    <v-dialog width="400" v-model="opened">
        <template #activator="{props}">
            <v-btn v-bind="props"
            prepend-icon="mdi-calendar"
            height="56" rounded="lg"
            class="text-body-large">
            Табель смен
        </v-btn>
        </template>
        <v-card rounded="lg">
            <v-card-item class="border-t border-e border-s">
                <v-card-title>Табель смен</v-card-title>
                <v-card-subtitle>{{ current }}</v-card-subtitle>
            </v-card-item>
            <v-card-text class="pa-0">
                <v-calendar ref="calendar"
                v-model="date"
                :events="events">
                    <template #event="{event}">
                        <div class="px-2" style="height: 20px" @click.stop="select(event.id)">
                            {{ event.name }}
                        </div>
                    </template>
                </v-calendar>
            </v-card-text>
            <v-card-actions>
                <v-btn icon="mdi-chevron-left" @click="calendar.prev()"/>
                <v-spacer/>
                <v-btn icon="mdi-chevron-right" @click="calendar.next()"/>
        </v-card-actions>
        </v-card>
    </v-dialog>

</template>

<script lang="ts">
import type { components } from '@/api';
import useAppStore from '@/store';
import { mapStores } from 'pinia';
import type { PropType } from 'vue';
import type { VCalendar } from 'vuetify/components';

export default {
    name: "WorkshiftPicker",
    props: {
        modelValue: String as PropType<components['schemas']['WorkshiftID'] | null>,
    },
    emits: {
        'update:modelValue': (event: components['schemas']['WorkshiftID'] | null) => event
    },
    data: () => ({
        opened: false,
        date: new Date(),
        workshifts: [] as components['schemas']['WorkshiftsList']
    }),
    computed: {
        ...mapStores(useAppStore),
        calendar() { return this.$refs.calendar as VCalendar },
        current(): string {
            return this.date.toLocaleDateString('ru-RU', {
                month: 'long', year: 'numeric',
            })
        },
        month(): number {return this.date.getMonth()},
        year(): number {return this.date.getFullYear()},
        range(): {start: Date, end: Date} {
            const from = new Date()
            from.setDate(1)
            from.setMonth(this.month)
            from.setFullYear(this.year)
            const to = new Date(from)
            to.setMonth(this.month+1)
            return {start: from, end: to}
        },
        events() { 
            return this.workshifts.map(item => ({
                id: item.id,
                name: item.name,
                start: new Date(item.started_at),
                end: new Date(item.finished_at),
                color: "white",
                allDay: false
            }))
        },
    },
    methods: {
        prev() {
            this.calendar.prev()
            this.refreshWorkshifts()
        },
        next() {
            this.calendar.next()
            this.refreshWorkshifts()
        },
        select(id: components['schemas']['WorkshiftID']) {
            this.$emit('update:modelValue', id)
            this.opened = false
        },
        async refreshWorkshifts(): Promise<void> {
            const res = await this.appStore.api.GET('/workshifts/queries/list', {
                params: {query: {start: this.range.start.toISOString(), end: this.range.end.toISOString()}}
            })
            this.workshifts = res.data ? res.data : []
        }
    },
    mounted() {
        this.refreshWorkshifts()
    }
}
</script>