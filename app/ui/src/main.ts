import { createApp } from "vue";
import { createPinia } from "pinia";
import App from "./App.vue";
import router from "./router";
import "@fontsource/bungee/400.css";
import "@fontsource-variable/hanken-grotesk/wght.css";
import "./style.css";
import { vBusy } from "./lib/busy";
import { vFocus } from "./lib/focus";
import { mockApi } from "./lib/config";
import { getToken, setToken } from "./lib/token";

// The mock has no Strava login, so start signed in (the e2e mock does the same).
if (mockApi && !getToken()) setToken("mock");

const app = createApp(App);
app.use(createPinia());
app.use(router);
app.directive("busy", vBusy);
app.directive("focus", vFocus);
app.mount("#app");
