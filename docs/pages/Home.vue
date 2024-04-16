<template>
  <section class="home">
    <TheNavbar light />
    <div class="hero is-fullheight is-primary">
      <div class="hero-body is-block">
        <div class="container has-text-centered">
          <div class="logo-rounded home-hero">
            <img src="../../static/img/icons/mstile-310x150.png" alt="Buefy" />
          </div>
          <h2 class="subtitle home-hero"></h2>

          <div class="home-hero">
            <pre
              class="npm"
            ><code><span class="is-unselectable"></span>account</code></pre>
          </div>
          <div class="home-hero">
            <pre
              class="npm"
            ><code><span class="is-unselectable"> </span>password</code></pre>
          </div>

          <div class="buttons">
            <router-link
              class="button is-medium home-hero"
              to="/documentation/start"
            >
              login
            </router-link>
          </div>
          <small class="home-hero">v{{ version }}</small>
        </div>
      </div>
    </div>

    <TheFooter />
  </section>
</template>

<script>
import ScrollReveal from "scrollreveal";
import TheNavbar from "../components/TheNavbar";
import TheFooter from "../components/TheFooter";
import Package from "../../package.json";
import expoData from "@/data/expo";
import sponsorsData from "@/data/sponsors";

export default {
  name: "App",
  components: {
    TheNavbar,
    TheFooter,
  },
  data() {
    return {
      version: Package.version,
      expo: expoData.filter((item) => {
        return item.featured;
      }),
      sponsors: sponsorsData,
    };
  },
  methods: {
    tweet() {
      const width = 575;
      const height = 400;
      const left = (window.screen.width - width) / 2;
      const top = (window.screen.height - height) / 2;
      const url = `https://twitter.com/share?url=${encodeURIComponent(
        document.location.protocol + "//" + document.location.host
      )}&text=My website made with Buefy!&hashtags=madewithbuefy`;
      const opts = `status=1,width=${width},height=${height},top=${top},left=${left}`;

      window.open(url, "", opts);
    },
    // getExpoImg(img) {
    //   return require(`@/assets/expo/${img}`);
    // },
    getSponsorImg(img) {
      return require(`@/assets/sponsors/${img}`);
    },
  },
  mounted() {
    const sr = ScrollReveal({
      duration: 400,
      delay: 200,
    });
    sr.reveal(".home-hero", { delay: 0, origin: "top" }, 200);
    sr.reveal(".features", 200);
  },
};
</script>
