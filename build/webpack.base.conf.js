
'use strict'
const path = require('path')
const utils = require('./utils')
const config = require('../config')
const vueLoaderConfig = require('./vue-loader.conf')
const { VueLoaderPlugin } = require('vue-loader')
function resolve_remote(dir) {
  return path.join(__dirname, 'node_modules', 'buefy', dir);
}
function resolve(dir) {
  return path.join(__dirname, '..', dir)
}
module.exports = {
  entry: {
    app: './docs/main.js'
  },
  output: {
    path: config.build.assetsRoot,
    filename: '[name].js',
    publicPath: process.env.NODE_ENV === 'production'
      ? config.build.assetsPublicPath
      : config.dev.assetsPublicPath
  },
  resolve: {
    extensions: ['.js', '.vue', '.json'],
    alias: {
      'vue$': 'vue/dist/vue.esm.js',
      '@': resolve('docs'),
      '@components': resolve_remote('src/components'),
      '@utils': resolve_remote('src/utils'),   //改为远程会报错：You may need an appropriate loader to handle this file type.
      '@src': resolve_remote('src'),
    }
  },
  module: {
    rules: [
      {
        test: /\.(js|vue)$/,
        loader: 'eslint-loader',
        enforce: 'pre',
        include: [resolve('docs'), resolve_remote('src')], //src改为远程会报错：You may need an appropriate loader to handle this file type.
        options: {
          formatter: require('eslint-friendly-formatter')
        }
      },
      {
        test: /\.vue$/,
        loader: 'vue-loader',
        options: vueLoaderConfig
      },
      {
        test: /\.js$/,
        loader: 'babel-loader',
        include: [resolve('docs'), resolve_remote('src')] //src改为远程会报错：You may need an appropriate loader to handle this file type.
      /* 
        presets: ['@babel/preset-env'],  //加了报错：odule build failed: Error: Requires Babel "^7.0.0-0", but was loaded with "6.26.3". If you are sure you have a compatible version of @babel/core, it is likely that something in your build process is loading the wrong version. Inspect the stack trace of this error to look for the first entry that doesn't mention "@babel/core" 
      or "babel-core" to see what is calling Babel. (While processing preset: "E:\\Project\\VSCode\\MyDataBase\\node_modules\\@babel\\preset-env\\lib\\index.js")
      */ 
      },
      {
        test: /\.(png|jpe?g|gif|svg)(\?.*)?$/,
        loader: 'url-loader',
        options: {
          limit: 10000,
          name: utils.assetsPath('img/[name].[hash:7].[ext]')
        }
      },
      {
        test: /\.(woff2?|eot|ttf|otf)(\?.*)?$/,
        loader: 'url-loader',
        options: {
          limit: 10000,
          name: utils.assetsPath('fonts/[name].[hash:7].[ext]')
        }
      },
      // {
      //   test: /\.scss$/,
      //   use: [
      //     'style-loader',
      //     'css-loader',
      //     'resolve-url-loader', // Add this line
      //     'sass-loader'
      //   ]
      // }

    ]
  },
  plugins: [
    new VueLoaderPlugin()
  ]
}
