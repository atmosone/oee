<template>
    <v-container>
        <v-row density="compact">
            <v-col cols="12">
                <h1>Equipment</h1>
            </v-col>
        </v-row>
        <v-row>
            <v-col></v-col>
        </v-row>
    </v-container>
</template>

<script lang="ts">
import useAppStore from '@/store';
import { mapStores } from 'pinia';

export default {
    name: "WorkshiftView",
    computed: {
        ...mapStores(useAppStore)
    }
}
</script>