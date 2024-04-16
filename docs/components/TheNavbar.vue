<template>
  <nav
    class="navbar docs-navbar is-spaced has-shadow"
    :class="{ 'is-primary is-transparent': light }"
  >
    <div class="container">
      <div class="navbar-brand">
        <router-link
          to="/"
          class="navbar-item"
          title="Buefy: lightweight UI components for Vue.js based on Bulma"
          active-class=""
        >
          <strong>MyDataBase</strong>
        </router-link>

        <span
          class="navbar-burger burger"
          :class="{ 'is-active': isMenuActive }"
          @click="isMenuActive = !isMenuActive"
        >
          <span />
          <span />
          <span />
        </span>
      </div>

      <div class="navbar-menu" :class="{ 'is-active': isMenuActive }">
        <div class="navbar-end">
          <router-link to="/" exact class="navbar-item"> Home </router-link>

          <router-link to="/vocabularies" class="navbar-item">
            Vocabularies
          </router-link>
          <!--wdw 没看到iport导包啊，怎么就直接到docs/documentation.vue了：
                    H:\VSCODE\MyDataBase\docs\data\routes.json
                    const router = new Router({-->

          <div class="navbar-item has-dropdown is-hoverable">
            <div class="navbar-link">Info</div>

            <div class="navbar-dropdown is-boxed">
              <strong class="navbar-item is-version">
                <span class="has-text-primary">Buefy version</span>
                <span class="has-text-grey">{{ version }}</span>
              </strong>
              <strong class="navbar-item is-version">
                <span class="has-text-bulma">Bulma version</span>
                <span class="has-text-grey">{{ bulmaVersion }}</span>
              </strong>

              <hr class="navbar-divider" />
              <a
                class="navbar-item"
                href="https://github.com/buefy/buefy/releases"
                target="_blank"
              >
                Changelogs
              </a>
            </div>
          </div>
        </div>
      </div>
    </div>
  </nav>
</template>

<script>
import buefyPackage from "../../package";
import bulmaPackage from "bulma/package";

export default {
  props: {
    light: Boolean,
  },
  data() {
    return {
      isMenuActive: false,
      version: buefyPackage.version,
      bulmaVersion: bulmaPackage.version,
    };
  },
  methods: {
    closeMenu() {
      this.isMenuActive = false;
    },
    toggleHtmlClip() {
      document.documentElement.classList.toggle(
        "is-clipped-touch",
        this.isMenuActive
      );
    },
  },
  mounted() {
    this.$eventHub.$on("navigate", this.closeMenu);
  },

  beforeDestroy() {
    this.$eventHub.$off("navigate", this.closeMenu);
  },
};
</script>
