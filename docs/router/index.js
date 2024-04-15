import Vue from 'vue'
import Router from 'vue-router'

import { afterEachGlobal } from './guards'
import routes from '@/data/routes'

Vue.use(Router)

function route(path, component) {
    return {
        path,
        name: path,
        meta: routes[path],
        component: () => import(`@/${component}`)
    }
}

// Templates
const Documentation = () => import('@/templates/Documentation')
const NotFound = () => import('@/404')

const router = new Router({
    mode: 'history',
    linkActiveClass: 'is-active',
    base: __dirname,
    routes: [
        route('/', 'Vocabularies'),
        {
            path: '/',
            component: Documentation,
            children: [
                // wdw
                route('vocabularies', 'Vocabularies')
            ]
        },
        // Global redirect
        // { path: '*', redirect: '404' }
        // 404 page
        {
            path: '*',
            name: 'notfound',
            meta: routes['notfound'],
            component: NotFound
        }
    ],
    scrollBehavior(to, from, savedPosition) {
        if (to.hash) {
            return {
                selector: to.hash
            }
        }
    }
})

router.afterEach(afterEachGlobal)

export default router
