import { reactive } from "vue";

import { fetchSite } from "./blogApi";

const state = reactive({
  site: null,
  loaded: false,
  loading: false,
  error: "",
});

export function useSiteState() {
  return state;
}

export async function loadSite(force = false) {
  if (state.loading) {
    return state.site;
  }

  if (state.loaded && !force) {
    return state.site;
  }

  state.loading = true;
  state.error = "";

  try {
    state.site = await fetchSite();
    state.loaded = true;
    return state.site;
  } catch (error) {
    state.error = error.message;
    throw error;
  } finally {
    state.loading = false;
  }
}

