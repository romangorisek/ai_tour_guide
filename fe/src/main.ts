import { createApp } from "vue";
import { createPinia } from "pinia";
import App from "./App.vue";
import router from "./router";
import { configureAuth } from "./api/client";
import { useTravelerStore } from "./stores/traveler";
import "./styles/app.css";

const pinia = createPinia();
const app = createApp(App).use(pinia);

const traveler = useTravelerStore(pinia);
configureAuth({
  getAccessToken: () => traveler.accessToken,
  refresh: traveler.fetchRefreshedTokens,
  onTokensChanged: traveler.setTokens,
  onSignedOut: () => {
    traveler.clear();
    void router.push({ name: "sign-in" });
  },
});

app.use(router).mount("#app");
