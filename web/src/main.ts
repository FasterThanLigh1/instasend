import { createApp } from "vue";
import App from "./App.vue";
import { startLanguage } from "./language";
import "./style.css";

startLanguage();
createApp(App).mount("#app");
