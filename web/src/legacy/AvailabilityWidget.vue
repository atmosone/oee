<template>
    <v-card>
        <v-card-item>
            <v-card-title>Доступность</v-card-title>
            <v-card-subtitle></v-card-subtitle>
            <template #append>
                <v-progress-circular/>
            </template>
        </v-card-item>
    </v-card>
</template>

<script lang="ts">
export default {
    name: "AvailabilityWidget",
    props: {
        
    },
}
</script>