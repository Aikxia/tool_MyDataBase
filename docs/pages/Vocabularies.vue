<template>
  <div style="overflow-x: scroll; margin-right: 15%">
    <div class="div_overflow">
      <section>
        <h4 class="title is-4">todaysVocabularies</h4>
        <b-button rounded @click="gen_days_to_schedule" type="is-dark"
          >gen days to schedule</b-button
        >
        <br /><br />
        <b-field grouped group-multiline>
          <div
            v-for="(column, index) in columnsTemplate"
            :key="index"
            class="control"
          >
            <b-checkbox v-model="column.visible">
              {{ column.title }}
            </b-checkbox>
          </div>
        </b-field>

        <!-- 分页的按钮会因为设置了固定表头而消失 -->

        <b-table
          id="table_todaysWords"
          :data="data_Vocabularies"
          ref="table"
          :opened-detailed="defaultOpenedDetails"
          detailed
          detail-key="id"
          :detail-transition="transitionName"
          hoverable
          custom-detail-row
          @details-open="(row) => details_open(row.sense_group_2)"
          :show-detail-icon="showDetailIcon"
          paginated
          per-page="50"
          aria-next-label="Next page"
          aria-previous-label="Previous page"
          aria-page-label="Page"
          aria-current-label="Current page"
          backend-sorting
          :default-sort-direction="defaultSortOrder"
          :default-sort="[sortField, sortOrder]"
          @sort="onSort"
          :sticky-header="true"
          striped
        >
          <!-- 这里的for循环如何实现循环内部判断字段为user.first_name时，然后根据showDetailIcon决定显示和隐藏
    <template v-if="showDetailIcon">
            {{ props.row.user.first_name }}
        </template>
        <template v-else>
            <a @click="props.toggleDetails(props.row)">
                {{ props.row.user.first_name }}
            </a>
        </template>
    -->
          <!-- 不显示性和名是因为 {{ props.row[column.field] }}只能取到第一层json数据，而娶不到嵌套的子结构体user -->
          <!-- 如何将tooltip加入到上面的for循环中？
    在你提供的代码中，b-table-column是Vue组件，通常用于构建表格。你想要在每个b-table-column中添加一个b-tooltip组件，以便当用户将鼠标悬停在列标题上时显示一个提示。
    为了实现这个功能，你需要将v-slot:header的用法应用到b-table-column的循环中。在这个修改后的代码中，我移除了v-for循环中的v-slot，因为它是多余的。v-slot:default是v-slot:default的缩写，
    它用于定义循环中每个b-table-column的默认插槽内容，即表格单元格中的显示内容。
同时，v-slot:header用于定义列标题的自定义内容。在这个插槽中，我添加了b-tooltip组件，并将column.label作为提示内容。当用户将鼠标悬停在列标题上时，b-tooltip会显示column.label作为提示信息。
请注意，b-table-column的v-for循环中的:key绑定应该是唯一的，通常使用每列的唯一标识符（如列的field或title）而不是索引index，这样可以提高渲染性能并避免潜在的渲染问题。
如果你的columnsTemplate数组中的每个对象都有一个唯一的field属性，你可以将:key="index"更改为:key="column.field"。： -->
          <b-table-column
            v-for="(column, index) in columnsTemplate"
            :key="index"
            :label="column.title"
            :visible="column.visible"
            :width="column.width"
            sortable
          >
            <!-- :bTooltip="column.label" -->
            <!-- 使用v-slot:default来定义列的内容 -->
            <template v-slot:default="props">
              {{ props.row[column.field] }}
            </template>

            <!--
                    使用v-slot:header来定义列标题的自定义内容
                    v-for后面的column和v-slot:header="{ column }"的column好像不是同一个变量，导致tooltip显示不出来？
                 -->
            <template v-slot:header="{ column }">
              <b-tooltip :label="column.my_label" append-to-body dashed>
                <!-- 在这里添加b-tooltip组件 -->
                {{ column.label }}
              </b-tooltip>
            </template>
          </b-table-column>

          <!-- wdw 没搞清这个props数据是怎么过来的 -->
          <template slot="detail" slot-scope="props">
            <h4 class="title is-5">SenseGroup:{{ props.row.dateStr }}</h4>

            <b-table
              id="table_todaysWords1"
              :data="props"
              ref="table"
              detailed
              detail-key="id"
              :detail-transition="transitionName"
              @details-open="(row) => details_open(row.sense_group_2)"
              :show-detail-icon="showDetailIcon"
              @sort="onSort"
              :sticky-header="true"
              striped
              class="div_overflow2"
            >
              <b-table-column
                v-for="(column, index) in props.row.Arr"
                :key="index"
                :label="column.title"
                :visible="column.visible"
                :width="column.width"
                sortable
              >
                <template>
                  {{ props.row.Arr[0] }}
                </template>
              </b-table-column>
            </b-table>

            <!-- <div class="div_overflow">
              <section>
                <h4 class="title is-5">SenseGroup:{{ props.row.word }}</h4>
                <b-field grouped group-multiline>
                  <div
                    v-for="(column, index) in columnsTemplate_SenseGroup"
                    :key="index"
                    class="control"
                  >
                    <b-checkbox v-model="column.visible">
                      {{ column.title }}
                    </b-checkbox>
                  </div>
                </b-field>

                <b-table
                  id="table_SenseGroup_inner"
                  :data="data_SenseGroup_inner"
                  ref="table"
                  paginated
                  per-page="50"
                  aria-next-label="Next page"
                  aria-previous-label="Previous page"
                  aria-page-label="Page"
                  aria-current-label="Current page"
                  backend-sorting
                  :default-sort-direction="defaultSortOrder"
                  :default-sort="[sortField, sortOrder]"
                  @sort="onSort"
                >
                  <b-table-column
                    v-for="(column, index) in columnsTemplate"
                    :key="index"
                    :label="column.title"
                    :visible="column.visible"
                    :width="column.width"
                    sortable
                  >
                    <template v-slot:default="props">
                      {{ props.row[column.field] }}
                    </template>
                  </b-table-column>
                </b-table>
              </section>
            </div> -->
          </template>
        </b-table>
      </section>
    </div>
    <br />
    <div class="div_overflow">
      <section>
        <!-- 使用 currentSenseGroup2 计算属性 -->
        <h4 class="title is-4">SenseGroup:{{ currentSenseGroup2 }}</h4>
        <b-field grouped group-multiline>
          <div
            v-for="(column, index) in columnsTemplate_SenseGroup"
            :key="index"
            class="control"
          >
            <b-checkbox v-model="column.visible">
              {{ column.title }}
            </b-checkbox>
          </div>
        </b-field>

        <b-table
          id="table_SenseGroup"
          :data="data_SenseGroup"
          ref="table"
          paginated
          per-page="50"
          aria-next-label="Next page"
          aria-previous-label="Previous page"
          aria-page-label="Page"
          aria-current-label="Current page"
          backend-sorting
          :default-sort-direction="defaultSortOrder"
          :default-sort="[sortField, sortOrder]"
          @sort="onSort"
          :sticky-header="columnsTemplate"
        >
          <b-table-column
            v-for="(column, index) in columnsTemplate"
            :key="index"
            :label="column.title"
            :visible="column.visible"
            :width="column.width"
            sortable
          >
            <!-- :bTooltip="column.label" -->
            <!-- 使用v-slot:default来定义列的内容 -->
            <template v-slot:default="props">
              {{ props.row[column.field] }}
            </template>
            <template v-slot:header="{ column }">
              <b-tooltip :label="column.my_label" append-to-body dashed>
                <!-- 在这里添加b-tooltip组件 -->
                {{ column.label }}
              </b-tooltip>
            </template>
          </b-table-column>
        </b-table>
      </section>
    </div>
    <br />

    <div class="div_overflow">
      <section>
        <h4 class="title is-4">Listen</h4>
        <b-table
          id="table_Query"
          :data="data_listen"
          ref="table"
          paginated
          per-page="50"
          aria-next-label="Next page"
          aria-previous-label="Previous page"
          aria-page-label="Page"
          aria-current-label="Current page"
          backend-sorting
          :default-sort-direction="defaultSortOrder"
          :default-sort="[sortField, sortOrder]"
          @sort="onSort"
        >
          <b-table-column
            v-for="(column, index) in columnsTemplate"
            :key="index"
            :label="column.title"
            :visible="column.visible"
            :width="column.width"
            sortable
          >
            <template v-slot:default="props">
              {{ props.row[column.field] }}
            </template>
          </b-table-column>
        </b-table>
      </section>
    </div>
    <br />
    <div class="div_overflow">
      <section>
        <h4 class="title is-4">Speak</h4>
        <b-table
          id="table_Speak"
          :data="data_Speak"
          ref="table"
          paginated
          per-page="50"
          aria-next-label="Next page"
          aria-previous-label="Previous page"
          aria-page-label="Page"
          aria-current-label="Current page"
          backend-sorting
          :default-sort-direction="defaultSortOrder"
          :default-sort="[sortField, sortOrder]"
          @sort="onSort"
        >
          <b-table-column
            v-for="(column, index) in columnsTemplate"
            :key="index"
            :label="column.title"
            :visible="column.visible"
            :width="column.width"
            sortable
          >
            <template v-slot:default="props">
              {{ props.row[column.field] }}
            </template>
          </b-table-column>
        </b-table>
      </section>
    </div>
    <br />
    <div class="div_overflow">
      <section>
        <h4 class="title is-4">Write</h4>
        <b-table
          id="table_Write"
          :data="data_Write"
          ref="table"
          paginated
          per-page="50"
          aria-next-label="Next page"
          aria-previous-label="Previous page"
          aria-page-label="Page"
          aria-current-label="Current page"
          backend-sorting
          :default-sort-direction="defaultSortOrder"
          :default-sort="[sortField, sortOrder]"
          @sort="onSort"
        >
          <b-table-column
            v-for="(column, index) in columnsTemplate"
            :key="index"
            :label="column.title"
            :visible="column.visible"
            :width="column.width"
            sortable
          >
            <template v-slot:default="props">
              {{ props.row[column.field] }}
            </template>
          </b-table-column>
        </b-table>
      </section>
    </div>
  </div>
</template>

<script>
import { mapState } from "vuex";
export default {
  filters: {
    /**
     * Filter to truncate string, accepts a length parameter
     */
    truncate(value, length) {
      return value.length > length ? value.substr(0, length) + "..." : value;
    },
  },
  data() {
    return {
      data_Vocabularies: [], //必须初始化，: [],不然会报错data_Vocabularies is not defined。但是如果重命名为data就不用·
      data_SenseGroup: [],
      data_SenseGroup_inner: [],
      data_listen: [],
      data_Speak: [],
      data_Write: [],
      defaultOpenedDetails: [], // 默认打开第一列的下拉详情
      showDetailIcon: true, // 默认展示箭头图标
      useTransition: true, // 默认采用过度特效
      columnsTemplate: [
        { title: "ID", my_label: "ID", field: "id", visible: false }, // visible影响的是上面是否勾选列可见
        {
          title: "word",
          my_label: "单词名称",
          field: "word",
          visible: true,
        },
        {
          title: "sw",
          my_label: "strip-word格式化",
          field: "sw",
          visible: false,
        },
        {
          title: "phonetic",
          my_label: "音标(以英语英标为主) ",
          field: "phonetic",
          visible: false,
        },
        {
          title: "definition",
          my_label: "英文释义，每行一个释义 ",
          field: "definition",
          visible: false,
        },
        {
          title: "translation",
          my_label: "中文释义，每行一个释义 ",
          field: "translation",
          visible: false,
          width: 120,
        },
        {
          title: "pos",
          my_label: "词语位置",
          field: "pos",
          visible: false,
        },
        {
          title: "collins",
          my_label: "柯林斯星级",
          field: "collins",
          visible: false,
        },
        {
          title: "oxford",
          my_label: "是否是牛津三千核心词汇",
          field: "oxford",
          visible: false,
        },
        {
          title: "tag",
          my_label: "标签与分类:zk/中考,gk/高考,cet4/四级",
          field: "tag",
          visible: false,
        },
        {
          title: "bnc",
          my_label: "英国国家语料库词频顺序",
          field: "bnc",
          visible: false,
        },
        {
          title: "frq",
          my_label: "当代语料库词频顺序 ",
          field: "frq",
          visible: false,
        },
        {
          title: "exchange",
          my_label: '时态复数等变换，使用 "/" 分割不同项目',
          field: "exchange",
          visible: true,
        },
        {
          title: "detail",
          my_label: "字典形式保存例句扩展信息,字典形式保存例句（待添加）",
          field: "detail",
          visible: false,
        },
        // 音频
        {
          title: "sense_group_eudic",
          label: "所属意群(欧路词典)",
          field: "sense_group_eudic",
          visible: true,
        },
        {
          title: "sense_group_desc_eudic",
          label: "所属意群(欧路词典)描述",
          field: "sense_group_desc_eudic",
          visible: false,
        },
        {
          title: "sense_group",
          label: "所属意群,顶级目录",
          field: "sense_group",
          visible: true,
        },
        {
          title: "sense_group_1",
          label: "所属意群,次级目录",
          field: "sense_group_1",
          visible: true,
        },
        {
          title: "sense_group_2",
          label: "所属意群,次次",
          field: "sense_group_2",
          visible: true,
        },
        {
          title: "similar_word_spelling",
          label: "结构类似的词",
          field: "similar_word_spelling",
          visible: false,
        },
        {
          title: "first_meeting_date",
          label: "首次记忆日期",
          field: "first_meeting_date",
          visible: false,
        },
        {
          title: "common_collection",
          label: "常见搭配,词伙",
          field: "common_collection",
          visible: false,
        },
        {
          title: "primary_association",
          label: "我自己的首要联想组合",
          field: "primary_association",
          visible: false,
        },
        {
          title: "familiarity_read",
          label: "读的熟悉度",
          field: "familiarity_read",
          visible: true,
        },
        {
          title: "familiarity_listen",
          label: "听的熟悉度",
          field: "familiarity_listen",
          visible: true,
        },
        {
          title: "familiarity_write",
          label: "写的熟悉度",
          field: "familiarity_write",
          visible: true,
        },
        {
          title: "familiarity_speak",
          label: "说的熟悉度",
          field: "familiarity_speak",
          visible: true,
        },
        {
          title: "translation_myself_inChinese",
          label: "我认为的中文释义,结合了所读资料以及实际应用",
          field: "translation_myself_inChinese",
          visible: true,
        },
        {
          title: "translation_myself_inEnglish",
          label: "我自己的英文释义",
          field: "translation_myself_inEnglish",
          visible: true,
        },
      ],
      columnsTemplate_SenseGroup: [
        { title: "ID", my_label: "ID", field: "id", visible: false }, // visible影响的是上面是否勾选列可见
        {
          title: "word",
          my_label: "单词名称",
          field: "word",
          visible: true,
        },
        {
          title: "sw",
          my_label: "strip-word格式化",
          field: "sw",
          visible: false,
        },
        {
          title: "phonetic",
          my_label: "音标(以英语英标为主) ",
          field: "phonetic",
          visible: false,
        },
        {
          title: "definition",
          my_label: "英文释义，每行一个释义 ",
          field: "definition",
          visible: false,
        },
        {
          title: "translation",
          my_label: "中文释义，每行一个释义 ",
          field: "translation",
          visible: false,
          width: 120,
        },
        {
          title: "pos",
          my_label: "词语位置",
          field: "pos",
          visible: false,
        },
        {
          title: "collins",
          my_label: "柯林斯星级",
          field: "collins",
          visible: false,
        },
        {
          title: "oxford",
          my_label: "是否是牛津三千核心词汇",
          field: "oxford",
          visible: false,
        },
        {
          title: "tag",
          my_label: "标签与分类:zk/中考,gk/高考,cet4/四级",
          field: "tag",
          visible: false,
        },
        {
          title: "bnc",
          my_label: "英国国家语料库词频顺序",
          field: "bnc",
          visible: false,
        },
        {
          title: "frq",
          my_label: "当代语料库词频顺序 ",
          field: "frq",
          visible: false,
        },
        {
          title: "exchange",
          my_label: '时态复数等变换，使用 "/" 分割不同项目',
          field: "exchange",
          visible: true,
        },
        {
          title: "detail",
          my_label: "字典形式保存例句扩展信息,字典形式保存例句（待添加）",
          field: "detail",
          visible: false,
        },
        // 音频
        {
          title: "sense_group_eudic",
          label: "所属意群(欧路词典)",
          field: "sense_group_eudic",
          visible: true,
        },
        {
          title: "sense_group_desc_eudic",
          label: "所属意群(欧路词典)描述",
          field: "sense_group_desc_eudic",
          visible: false,
        },
        {
          title: "sense_group",
          label: "所属意群,顶级目录",
          field: "sense_group",
          visible: true,
        },
        {
          title: "sense_group_1",
          label: "所属意群,次级目录",
          field: "sense_group_1",
          visible: true,
        },
        {
          title: "sense_group_2",
          label: "所属意群,次次",
          field: "sense_group_2",
          visible: true,
        },
        {
          title: "similar_word_spelling",
          label: "结构类似的词",
          field: "similar_word_spelling",
          visible: false,
        },
        {
          title: "first_meeting_date",
          label: "首次记忆日期",
          field: "first_meeting_date",
          visible: false,
        },
        {
          title: "common_collection",
          label: "常见搭配,词伙",
          field: "common_collection",
          visible: false,
        },
        {
          title: "primary_association",
          label: "我自己的首要联想组合",
          field: "primary_association",
          visible: false,
        },
        {
          title: "familiarity_read",
          label: "读的熟悉度",
          field: "familiarity_read",
          visible: true,
        },
        {
          title: "familiarity_listen",
          label: "听的熟悉度",
          field: "familiarity_listen",
          visible: true,
        },
        {
          title: "familiarity_write",
          label: "写的熟悉度",
          field: "familiarity_write",
          visible: true,
        },
        {
          title: "familiarity_speak",
          label: "说的熟悉度",
          field: "familiarity_speak",
          visible: true,
        },
        {
          title: "translation_myself_inChinese",
          label: "我认为的中文释义,结合了所读资料以及实际应用",
          field: "translation_myself_inChinese",
          visible: true,
        },
        {
          title: "translation_myself_inEnglish",
          label: "我自己的英文释义",
          field: "translation_myself_inEnglish",
          visible: true,
        },
      ],
      total: 0,
      loading: false,
      sortField: "vote_count",
      sortOrder: "desc",
      defaultSortOrder: "desc",
      // page: 1,
      // perPage: 20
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
  computed: {
    transitionName() {
      if (this.useTransition) {
        return "fade";
      }
    },
    // 使用 mapState 辅助函数来映射 store 中的 currentSenseGroup2 到计算属性
    ...mapState(["currentSenseGroup2"]),
  },
  methods: {
    /*
     * Load async data
     */
    loadAsyncData() {
      this.loading = true;
      this.$http
        .get(`http://localhost:8081/query/todayswords`)
        .then(({ data }) => {
          // api.themoviedb.org manage max 1000 pages
          this.data_Vocabularies = [];
          this.total = 0;
          // 遍历数组并按照字段赋值
          data.forEach((item) => {
            this.data_Vocabularies.push(item);
          });
          this.loading = false;
        })
        .catch((error) => {
          this.data_Vocabularies = [];
          this.total = 0;
          this.loading = false;
          throw error;
        });
    },
    /*
     * Handle page-change event
     */
    onPageChange(page) {
      this.page = page;
      this.loadAsyncData();
    },
    /*
     * Handle sort event
     */
    onSort(field, order) {
      this.sortField = field;
      this.sortOrder = order;
      this.loadAsyncData();
    },
    /*
     * Type style in relation to the value
     */
    type(value) {
      const number = parseFloat(value);
      if (number < 6) {
        return "is-danger";
      } else if (number >= 6 && number < 8) {
        return "is-warning";
      } else if (number >= 8) {
        return "is-success";
      }
    },
    gen_days_to_schedule() {
      this.$http.get(`http://localhost:8081/insert/gen_days_to_schedule`);
    },
    details_open(label) {
      this.$http
        .post(`http://localhost:8081/query/sense_group_2`, { label: label })
        .then(({ data }) => {
          this.data_SenseGroup_inner = [];
          data.forEach((item) => {
            this.data_SenseGroup_inner.push(item);
          });
        })
        .catch((error) => {
          console.error(error);
        });
    },
  },
  mounted() {
    this.loadAsyncData();
  },
  watch: {
    // 监听 sharedData 计算属性的变化
    currentSenseGroup2(newValue, oldValue) {
      this.$http
        .post(`http://localhost:8081/query/sense_group_2`, { label: newValue })
        .then(({ data }) => {
          this.data_SenseGroup = [];
          data.forEach((item) => {
            this.data_SenseGroup.push(item);
          });
        })
        .catch((error) => {
          console.error(error);
        });
    },
  },
};
</script>
