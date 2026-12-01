<template>
  <v-app>
    <v-main>
      <router-view/>
    </v-main>
  </v-app>
</template>

<script lang="ts">
export default {
  name: "App",
  components: {},
  data: () => ({
    menu: true,
  })
}
</script>
