<template>
    <div>
        <article class="content">
        <p>
            Buefy has no dependencies aside from Bulma. But sometimes we need to add a very specific functionality to our application.
        </p>
        <p>
            These extensions are some examples of how you can extend some of the components using external libraries.
            And by no means is the only ones "supported", you can play with it and add basically anything you may want.
        </p>
        <p>
            Also, don't forget to add a Pull Request if you've made one :)
        </p>
        <blockquote>
            All examples shown here are not built-in Buefy, you have to install dependencies for each one.
        </blockquote>
    </article>

    <section>
        <b-field grouped group-multiline>
    <div v-for="(column, index) in columnsTemplate"
                :key="index"
                class="control">
                <b-checkbox v-model="column.visible">
                    {{ column.title }}
                </b-checkbox>
    </div>
    </b-field>

<b-table
    :data="data"
    ref="table"
    paginated
    per-page="5"
    :opened-detailed="defaultOpenedDetails"
    detailed
    detail-key="id"
    :detail-transition="transitionName"
    @details-open="(row) => $buefy.toast.open(`Expanded ${row.user.first_name}`)"
    :show-detail-icon="showDetailIcon"
    aria-next-label="Next page"
    aria-previous-label="Previous page"
    aria-page-label="Page"
    aria-current-label="Current page">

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
    <b-table-column v-for="(column, index) in columnsTemplate"
                :key="index"
                :label="column.title"
                :visible="column.visible"
                v-slot="props">
                {{ props.row[column.field] }}
                <span>
        </span>
    </b-table-column>

    <template #detail="props">
        <article class="media">
            <figure class="media-left">
                <p class="image is-64x64">
                    <img src="/static/img/placeholder-128x128.png">
                </p>
            </figure>
            <div class="media-content">
                <div class="content">
                    <p>
                        <strong>{{ props.row.user.first_name }} {{ props.row.user.last_name }}</strong>
                        <small>@{{ props.row.user.first_name }}</small>
                        <small>31m</small>
                        <br>
                        Lorem ipsum dolor sit amet, consectetur adipiscing elit.
                        Proin ornare magna eros, eu pellentesque tortor vestibulum ut.
                        Maecenas non massa sem. Etiam finibus odio quis feugiat facilisis.
                    </p>
                </div>
            </div>
        </article>
    </template>
</b-table>
    </section>
    </div>
</template>



<script>
    const data = require('@/data/sample.json')

    export default {
        data() {
            return {
                data,
                defaultOpenedDetails: [1],
                showDetailIcon: true, //默认展示箭头图标
                useTransition: true,   //默认采用过度特效
                columnsTemplate: [
                    { title: 'ID', field: 'id', visible: true },
                    { title: 'First Name', field: 'first_name', visible: true },
                    { title: 'Last Name', field: 'last_name', visible: true },
                    { title: 'Date', field: 'date', visible: true },
                    { title: 'Gender', field: 'gender', visible: true }
                ]
            }
        },
        computed: {
            transitionName() {
                if (this.useTransition) {
                    return 'fade'
                }
            }
        }
    }
</script>