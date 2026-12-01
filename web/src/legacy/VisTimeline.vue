<template>
  <div class="timeline-wrapper">
    <div ref="timelineContainer"></div>
  </div>
</template>

<script lang="ts">
import { defineComponent, type PropType } from 'vue';
import {
  Timeline,
  type TimelineOptions,
  type TimelineItem,
  type TimelineGroup,
  type IdType,
  type DateType
} from 'vis-timeline/standalone';
import 'vis-timeline/styles/vis-timeline-graph2d.css';

export interface MachineGroup extends TimelineGroup {
  id: number | string;
  content: string;
}

export interface ShiftEventItem extends TimelineItem {
  id: number | string;
  group: number | string;
  content: string;
  start: DateType;
  end?: DateType;
  className?: string;
  title?: string;
}

export default defineComponent({
  name: 'ProductionTimeline',
  props: {
    groups: {
      type: Array as PropType<MachineGroup[]>,
      required: true
    },
    items: {
      type: Array as PropType<ShiftEventItem[]>,
      required: true
    },
    min: {
      type: [Date, String, Number] as PropType<DateType>,
      default: undefined
    },
    max: {
      type: [Date, String, Number] as PropType<DateType>,
      default: undefined
    }
  },
  emits: {
    'select-item': (selectedIds: IdType[]) => Array.isArray(selectedIds)
  },
  data: () =>({
    timeline: null as Timeline | null
  }),
  mounted() {
    const container = this.$refs.timelineContainer as HTMLElement;
    const startWindow = this.min ? new Date(this.min) : new Date();
    const endWindow = new Date(startWindow.getTime() + 60 * 60 * 1000);
    const options: TimelineOptions = {
      stack: false,
      orientation: 'top',
      min: this.min,
      max: this.max,
      start: startWindow,
      end: endWindow,  
      zoomMin: 1000 * 60,
      zoomMax: 1000 * 60 * 60 * 24 * 7,
      multiselect: true,
      tooltip: {
        followMouse: true,
        delay: 100
      }
    };

    this.timeline = new Timeline(container, this.items, this.groups, options);

    this.timeline.on('select', (properties: { items: IdType[] }) => {
      this.$emit('select-item', properties.items);
    });
  },

  watch: {
    items: {
      deep: true,
      handler(newItems: ShiftEventItem[]) {
        this.timeline?.setItems(newItems);
      }
    },
    groups: {
      deep: true,
      handler(newGroups: MachineGroup[]) {
        this.timeline?.setGroups(newGroups);
      }
    },
    min(newMin: DateType | undefined) {
      this.timeline?.setOptions({ min: newMin });
      if (newMin && this.max) {
        this.timeline?.setWindow(newMin, this.max);
      }
    },
    max(newMax: DateType | undefined) {
      this.timeline?.setOptions({ max: newMax });
      if (this.min && newMax) {
        this.timeline?.setWindow(this.min, newMax);
      }
    }
  },

  beforeUnmount() {
    this.timeline?.destroy();
  }
});
</script>


<style scoped>
.timeline-wrapper {
  width: 100%;
  background-color: rgb(var(--v-theme-surface));
  color: rgb(var(--v-theme-on-surface));
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-top: none;
  border-radius: 6px;
  overflow: hidden;
  font-family: inherit;
}

/* Основной контейнер */
:deep(.vis-timeline) {
  border: none;
  background-color: rgb(var(--v-theme-surface));
  color: rgb(var(--v-theme-on-surface));
}

/* Левая колонка со станками и верхняя шкала времени */
:deep(.vis-panel.vis-left),
:deep(.vis-panel.vis-top) {
  box-shadow: 0px 1px 2px 0px rgba(var(--v-shadow-color), var(--v-shadow-key-opacity, 0.3)), 0px 1px 3px 1px rgba(var(--v-shadow-color), var(--v-shadow-ambient-opacity, 0.15));
  background-color: rgb(var(--v-theme-background));
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
}

:deep(.vis-panel.vis-center) {
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
}

:deep(.vis-labelset .vis-label) {
  color: rgb(var(--v-theme-on-background));
  border-bottom: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  font-weight: 500;
  font-size: 12px;
}

/* Подписи времени на оси X */
:deep(.vis-time-axis .vis-text) {
  color: rgba(var(--v-theme-on-background), 0.7);
  font-size: 12px;
}

/* Линии сетки */
:deep(.vis-foreground .vis-group),
:deep(.vis-time-axis .vis-grid.vis-minor),
:deep(.vis-time-axis .vis-grid.vis-major) {
  border-color: rgba(var(--v-border-color), var(--v-border-opacity));
}

/* Блоки состояний (привязаны к цветам палитры Vuetify) */
:deep(.vis-item) {
  border-radius: 10px;
  height: 50px;
  display: flex;
  align-items: center;
  font-size: 14px;
  border: 2px;
  font-weight: bold;
}

:deep(.vis-item.worktime) {
  background-color: rgb(var(--v-theme-success), 0.75);
  border-color: rgb(var(--v-theme-success));
  color: rgb(var(--v-theme-on-success));
}

:deep(.vis-item.downtime) {
  background-color: rgb(var(--v-theme-error), 0.75);
  border-color: rgb(var(--v-theme-error));
  color: rgb(var(--v-theme-on-error));
}

/* Выделение блока при клике */
:deep(.vis-item.vis-selected) {
  border: 2px solid rgb(var(--v-theme-primary));
  box-shadow: 0 0 8px rgba(var(--v-theme-primary), 0.45);
  z-index: 2;
}

/* Всплывающая подсказка (стиль v-tooltip) */
:deep(.vis-tooltip) {
  background-color: rgb(var(--v-theme-surface-variant)) !important;
  color: rgb(var(--v-theme-on-surface-variant)) !important;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)) !important;
  border-radius: 4px !important;
  padding: 6px 10px !important;
  font-family: inherit !important;
  font-size: 12px !important;
  box-shadow: 0 3px 8px rgba(0, 0, 0, 0.25) !important;
}
</style>