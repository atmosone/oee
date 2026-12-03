<template>
  <v-card>
    <v-card-item>
      <v-card-title>Новое оборудование</v-card-title>
      <v-card-subtitle>Регистрация нового оборудования</v-card-subtitle>
    </v-card-item>
    <v-card-text>
      <v-text-field v-model="id"/>
      <v-text-field v-model="name"/>
      <v-text-field v-model="category"/>
    </v-card-text>
    <v-card-actions>
      <v-btn :disabled="disabled"
      @click="submit"/>
    </v-card-actions>
  </v-card>
</template>

<script lang="ts">
import createClient from 'openapi-fetch';
import type { paths, components } from './openapi/openapi';

const client = createClient<paths>({ baseUrl: "" })
export default {
  name: "CreateEquipmentForm",
  emits: {
    create: (event: components['schemas']['CreateEquipmentCommand']['id']) => event,
  },
  data: () => ({
    id: null as components['schemas']['CreateEquipmentCommand']['id'] | null,
    name: null as components['schemas']['CreateEquipmentCommand']['name'] | null,
    category: null as components['schemas']['CreateEquipmentCommand']['category'] | null,
  }),
  computed: {
    disabled(): boolean { return (!this.id || !this.name || !this.category) }
  },
  methods: {
    reset() {
      this.id = null
      this.name = null
      this.category = null
    },
    async submit(): Promise<void> {
      if (!this.id || !this.name || !this.category) return
      const body = <components['schemas']['CreateEquipmentCommand']>{
        id: this.id,
        name: this.name,
        category: this.category
      }
      const res = await client.POST('/commands/create_equipment', {body})
      if (!res.response.ok) return
      this.$emit('create', this.id)
      this.reset()
    }
  },
}
</script>
