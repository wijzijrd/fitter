<script setup lang="ts">
import { nextTick, onMounted, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import { guildClient } from "../lib/connect";
import { useCatalogStore } from "../stores/catalog";
import { errorMessage } from "../lib/errors";

const router = useRouter();
const catalog = useCatalogStore();
const form = reactive({ name: "", description: "", focusSports: [] as string[] });
const errors = reactive({ name: "", sports: "" });
const creating = ref(false);
const createError = ref("");

async function loadSports(): Promise<void> {
  createError.value = "";
  try {
    await catalog.ensureLoaded();
  } catch (err) {
    createError.value = errorMessage(err, "Sports didn't load. Reload the page.");
  }
}
onMounted(loadSports);

async function submit(): Promise<void> {
  errors.name = form.name.trim() ? "" : "Give the guild a name.";
  errors.sports = form.focusSports.length ? "" : "Pick at least one focus sport.";
  if (errors.name || errors.sports) {
    await nextTick();
    document.querySelector<HTMLElement>(errors.name ? "#gc-name" : "#gc-sports input")?.focus();
    return;
  }
  creating.value = true;
  createError.value = "";
  try {
    const resp = await guildClient.createGuild({ ...form });
    router.push(`/guilds/${resp.guild!.id}`);
  } catch (err) {
    createError.value = errorMessage(err, "The guild wasn't created. Try again.");
  } finally {
    creating.value = false;
  }
}
</script>

<template>
  <main class="guild-page">
    <router-link to="/guilds" class="back">← My guilds</router-link>
    <h1>New guild</h1>
    <form novalidate @submit.prevent="submit">
      <div class="rb-field">
        <label for="gc-name">Name</label>
        <input id="gc-name" v-model="form.name" class="input" maxlength="80" autocomplete="off" :aria-invalid="!!errors.name" aria-describedby="gc-name-error" />
        <span id="gc-name-error" class="field-error">{{ errors.name }}</span>
      </div>
      <div class="rb-field">
        <label for="gc-desc">Description <small>optional</small></label>
        <textarea id="gc-desc" v-model="form.description" class="input" rows="3" maxlength="500" />
      </div>
      <fieldset id="gc-sports" class="rb-field guild-sports" aria-describedby="gc-sports-error">
        <legend>Focus sports</legend>
        <label v-for="g in catalog.sportGroups" :key="g.group" class="choice choice--pill">
          <input v-model="form.focusSports" type="checkbox" :value="g.group" />{{ g.label }}
        </label>
      </fieldset>
      <p id="gc-sports-error" class="rb-field"><span class="field-error" role="status">{{ errors.sports }}</span></p>
      <p v-if="createError" class="guild-notice" role="alert">{{ createError }}</p>
      <button type="submit" class="pill pill--primary" v-busy="creating">{{ creating ? "Creating…" : "Create guild" }}</button>
    </form>
  </main>
</template>
