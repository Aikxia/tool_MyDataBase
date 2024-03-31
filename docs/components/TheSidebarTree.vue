<template>
  <aside class="sidebar">
    <div class="sidebar-menu">
      <sidebar-search />
      <template v-for="(items, i) in data">
        <p class="sidebar-label" :key="items.category">
          {{ items.category }}
        </p>
        <ul :key="i">
          <li v-for="item in normalizedData(items.pages)" :key="item.title">
            <router-link v-if="item.title" :to="item.path">
              <span class="sidebar-menu-text">{{ item.title }}</span>
              <!-- <b-tag v-if="item.isNew" type="is-success">New!</b-tag>
              <b-tag v-if="item.isUpdated" type="is-info">Updated</b-tag> -->
            </router-link>
          </li>
        </ul>
      </template>
    </div>
    <el-tree
      :class="eltree"
      :data="localData"
      :props="defaultProps"
      @node-click="handleNodeClick"
    ></el-tree>
    <a class="sidebar-btt" role="button" @click="backToTop">
      <b-icon icon="arrow-expand-up" size="is-small" />
      <span>闭合至所有一级目录</span>
    </a>
  </aside>
</template>



<script>
import routes from "@/data/routes";
import SidebarSearch from "./SidebarSearch.vue";

import { Tree as ElTree } from "element-ui";
import "element-ui/lib/theme-chalk/index.css";

export default {
  components: {
    SidebarSearch,
    ElTree,
  },
  props: {
    data: Array,
  },
  data() {
    return {
      localData: [
        {
          label: "一级 1",
          children: [
            {
              label: "二级 1-1",
              children: [
                {
                  label: "三级 1-1-1",
                },
              ],
            },
          ],
        },
        {
          label: "一级 2",
          children: [
            {
              label: "二级 2-1",
              children: [
                {
                  label: "三级 2-1-1",
                },
              ],
            },
            {
              label: "二级 2-2",
              children: [
                {
                  label: "三级 2-2-1",
                },
              ],
            },
          ],
        },
        {
          label: "一级 3",
          children: [
            {
              label: "二级 3-1",
              children: [
                {
                  label: "三级 3-1-1",
                },
              ],
            },
            {
              label: "二级 3-2",
              children: [
                {
                  label: "三级 3-2-1",
                },
              ],
            },
          ],
        },
      ],
      defaultProps: {
        children: "children",
        label: "label",
      },
    };
  },
  methods: {
    normalizedData(items) {
      return items.map((item) => {
        return typeof item === "string" ? routes[item] : item;
      });
    },
    backToTop() {
      window.scroll({
        top: 0,
        behavior: "smooth",
      });
    },
    //wdw
    handleNodeClick(data) {
      console.log(data);
    },
  },
};
</script>
