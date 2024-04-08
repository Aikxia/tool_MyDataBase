<template>
  <aside class="sidebar" style="width: 16rem">
    <div class="sidebar-menu">
      <sidebar-search />
    </div>

    <div class="horizonal-container">
      <!-- Left side -->
      <div>
        <el-tree
          id="tree_1to2"
          :class="eltree"
          :data="localData_1to2"
          :props="defaultProps"
          :load="loadNode"
          @check-change="handleCheckChange"
          @node-click="handleNodeClick"
          show-checkbox
        ></el-tree>
      </div>

      <!-- Right side -->
      <div>
        <el-tree
          id="tree_2toN"
          :class="eltree"
          :data="localData_3toN"
          :props="defaultProps"
          :load="loadNode"
          @check-change="handleCheckChange"
          @node-click="handleNodeClick_senseGroup2"
          show-checkbox
        ></el-tree>
      </div>
    </div>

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
      localData_1to2: [],
      localData_3toN: [],
      defaultProps: {
        label: "label",
        children: "children",
        isLeaf: "leaf", //告知 Tree 某个节点是否为叶子节点,true=不显示下拉三角形
      },
    };
  },
  methods: {
    //wdw作用?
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
    // handleCheckChange(data, checked, indeterminate) {
    //   console.log(data, checked, indeterminate);
    // },

    /* 
    发现：点击三角形不触发但是点击文字触发
    点击node没反应是因为<el-tree>的lazy
    */
    handleNodeClick(data) {
      /* 
      length 函数在 JavaScript 中用于获取数组的长度，但在你的代码中，
      data.children 可能是一个对象或者其他类型的数据结构，而不是数组。如果 data.children 是一个数组，你应该使用 data.children.length 来获取其长度。
      this.$http.post 可能是基于 Vue.js 的 Axios 库的调用，确保你已经安装并配置了 Axios。以下是修正后的代码：
      */
      if (data.children && data.children.length == 0) {
        // 检查data是否存在并且有元素
        // 构建请求体
        const postData = { label: data.label };
        // 发送 POST 请求
        this.$http
          .post(`http://localhost:8081/query/tree_3toN`, postData)
          .then(({ data }) => {
            //不能换为response，不然无法解析
            this.localData_3toN = [];
            data.forEach((item) => {
              this.localData_3toN.push(item);
            });
          })
          .catch((error) => {
            // 处理错误
            console.error(error);
          });
      }
    },
    handleNodeClick_senseGroup2(data) {
      /* 
      同时将点击的字符串存入共享数据池
       const data = { '1': '2' };         this.$store.commit('setMyData', data);}
      */
      this.$store.commit("updatecurrentSenseGroup2", data.label);
    },
    /*
     * Load async data
     */
    loadAsyncData() {
      this.loading = true;
      this.$http
        .get(`http://localhost:8081/query/tree_1to2`)
        .then(({ data }) => {
          // api.themoviedb.org manage max 1000 pages
          this.localData_1to2 = [];
          // 遍历数组并按照字段赋值
          data.forEach((item) => {
            this.localData_1to2.push(item);
          });
          this.loading = false;
        })
        .catch((error) => {
          this.data = [];
          this.total = 0;
          this.loading = false;
          throw error;
        });
    },
  },
  mounted() {
    this.loadAsyncData();
  },
};
</script>
