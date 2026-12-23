<script setup lang="ts">
import { onMounted, ref } from "vue";
import { guildClient } from "../lib/connect";
import { useCatalogStore } from "../stores/catalog";
import type { Guild } from "../gen/fitter/v1/guild_pb";
import { errorMessage } from "../lib/errors";
import { plural } from "../lib/schedule";

const catalog = useCatalogStore();
const guilds = ref<Guild[]>([]);
const loading = ref(true);
const error = ref("");
const sportLabel = (key: string) => catalog.sportGroups.find((g) => g.group === key)?.label ?? key;

async function load(): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const [resp] = await Promise.all([guildClient.listMyGuilds({}), catalog.ensureLoaded()]);
    guilds.value = resp.guilds;
  } catch (err) {
    error.value = errorMessage(err, "Guilds didn't load. Try again.");
  } finally {
    loading.value = false;
  }
}
onMounted(load);
</script>

<template>
  <main class="guild-page">
    <header class="guild-head">
      <h1>My guilds</h1>
      <router-link to="/guilds/new" class="pill pill--primary">New guild</router-link>
    </header>

    <div v-if="error" class="guild-notice" role="alert">
      <p>{{ error }}</p>
      <button type="button" class="pill" @click="load">Try again</button>
    </div>
    <p v-else-if="loading" aria-live="polite">Loading guilds…</p>
    <p v-else-if="!guilds.length">You're not in a guild yet. Start one for your crew.</p>
    <ul v-else class="guild-list">
      <li v-for="g in guilds" :key="g.id">
        <router-link :to="`/guilds/${g.id}`">
          <b>{{ g.name }}</b>
          <small>{{ g.focusSports.map(sportLabel).join(" · ") }} — {{ plural(g.memberCount, "member") }}</small>
        </router-link>
      </li>
    </ul>
  </main>
</template>
