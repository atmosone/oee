<template>
  <v-card>
    <v-card-item>
      <v-card-title>Новая линия</v-card-title>
      <v-card-subtitle>Регистрация новой линии</v-card-subtitle>
    </v-card-item>
    <v-card-text>
      <v-text-field v-model="id" label="Идентификатор"/>
      <v-text-field v-model="name" label="Наименование"/>
    </v-card-text>
    <v-card-actions>
      <v-btn :disabled="disabled" @click="submit"/>
    </v-card-actions>
  </v-card>
</template>

<script lang="ts">
import createClient from 'openapi-fetch';
import type { components, paths } from './openapi/openapi';

const client = createClient<paths>({})
export default {
  name: "CreateLineForm",
  emits: {
    create: (event: components['schemas']['CreateLineCommand']['id']) => event,
  },
  data: () => ({
    id: null as components['schemas']['CreateLineCommand']['id'] | null,
    name: null as components['schemas']['CreateLineCommand']['name'] | null,
  }),
  computed: {
    disabled(): boolean { return (!this.id || !this.name) }
  },
  methods: {
    reset(): void {
      this.id = null
      this.name = null
    },
    async submit(): Promise<void> {
      if (!this.id || !this.name) return
      const body = <components['schemas']['CreateLineCommand']>{
        id: this.id,
        name: this.name
      }
      const res = await client.POST('/commands/create_line', { body })
      if (!res.response.ok) return
      this.$emit('create', this.id)
      this.reset()
    }
  },
}
</script>
