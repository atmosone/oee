<template>
    <v-app-bar>
        <v-app-bar-title class="font-weight-black">Workflow</v-app-bar-title>
        <template #append>
            <v-tabs fixed-tabs>
                <v-tab text="Главная" to="/qualification" variant="text"/>
                <v-tab text="Квалификация" to="/qualification" variant="text"/>
                <v-tab text="Аналитика" to="/analytics" varian="text"/>
            </v-tabs>
        </template>
    </v-app-bar>
</template>

<script lang="ts">
export default {
    name: "BarWidget",
}
</script>