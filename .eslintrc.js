// http://eslint.org/docs/user-guide/configuring

module.exports = {
  env: {
    jest: true,
  },
  extends: [
    'buefy',
  ],
  rules: {
    "max-len": ["error", { "code": 300 }],
    'vue/attributes-order': 'off',
    'vue/html-self-closing': ['error', {
      'html': {
        'void': 'never',
        'normal': 'always',
        'component': 'always'
      },
      'svg': 'always',
      'math': 'always',
      //   'max-depth': 'off',
  //   "vue/html-indent": ["error", {
  //     "attribute": 16,       // 属性缩进大小
  //     "baseIndent": 8,      // 基础缩进级别
  //     "closeTag": 0,        // 关闭标签缩进大小
  //     "alignAttributesVertically": false, // 是否垂直对齐属性
  //     "ignores": []        // 忽略的元素或模式
  //   }],
  //   "indent": ["error", 2, {
  //     "SwitchCase": 1,
  //     "VariableDeclarator": 1,
  //     "outerIIFEBody": 1,
  //     "MemberExpression": 1,
  //     "FunctionDeclaration": { "parameters": "first" },
  //     "FunctionExpression": { "parameters": "first" },
  //     "CallExpression": { "arguments": "first" },
  //     "ArrayExpression": 1,
  //     "ObjectExpression": 1,
  //     "SequenceExpression": 1,
  //     "ImportDeclaration": 1
  //   }]
  // },
  // "overrides": [
  //   {
  //     "files": ["**/*.vue"],
  //     "rules": {
  //       "indent": ["error", 2, {
  //         "SwitchCase": 1,
  //         "VariableDeclarator": 1,
  //         "outerIIFEBody": 1,
  //         "MemberExpression": 1,
  //         "FunctionDeclaration": { "parameters": "first" },
  //         "FunctionExpression": { "parameters": "first" },
  //         "CallExpression": { "arguments": "first" },
  //         "ArrayExpression": 1,
  //         "ObjectExpression": 1,
  //         "SequenceExpression": 1,
  //         "ImportDeclaration": 1
  //       }]
    }],
    'max-depth': 'off'
  }
}
