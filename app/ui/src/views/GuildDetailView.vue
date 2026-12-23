<script setup lang="ts">
import { ref, watch } from "vue";
import { Code, ConnectError } from "@connectrpc/connect";
import { guildClient } from "../lib/connect";
import { useCatalogStore } from "../stores/catalog";
import { GuildRole, type Guild, type GuildMember } from "../gen/fitter/v1/guild_pb";
import { errorMessage } from "../lib/errors";

const props = defineProps<{ id: string }>();
const catalog = useCatalogStore();
const guild = ref<Guild>();
const members = ref<GuildMember[]>([]);
const error = ref("");
const sportLabel = (key: string) => catalog.sportGroups.find((g) => g.group === key)?.label ?? key;
const roleLabel: Partial<Record<GuildRole, string>> = { [GuildRole.FOUNDER]: "Founder", [GuildRole.OFFICER]: "Officer" };

async function load(): Promise<void> {
  error.value = "";
  guild.value = undefined;
  try {
    const [resp] = await Promise.all([guildClient.getGuild({ guildId: props.id }), catalog.ensureLoaded()]);
    guild.value = resp.guild;
    members.value = resp.members;
  } catch (err) {
    error.value =
      ConnectError.from(err).code === Code.NotFound
        ? "That guild doesn't exist, or you're not in it."
        : errorMessage(err, "The guild didn't load. Try again.");
  }
}
watch(() => props.id, load, { immediate: true });
</script>

<template>
  <main class="guild-page">
    <router-link to="/guilds" class="back">← My guilds</router-link>
    <div v-if="error" class="guild-notice" role="alert">
      <p>{{ error }}</p>
      <button type="button" class="pill" @click="load">Try again</button>
    </div>
    <p v-else-if="!guild" aria-live="polite">Loading guild…</p>
    <template v-else>
      <h1>{{ guild.name }}</h1>
      <p v-if="guild.description">{{ guild.description }}</p>
      <h2>Focus sports</h2>
      <p>{{ guild.focusSports.map(sportLabel).join(" · ") }}</p>
      <h2>Members</h2>
      <ul class="guild-list">
        <li v-for="m in members" :key="m.userId" class="guild-member">
          <b>{{ m.name }}</b>
          <small v-if="roleLabel[m.role]">{{ roleLabel[m.role] }}</small>
        </li>
      </ul>
    </template>
  </main>
</template>
