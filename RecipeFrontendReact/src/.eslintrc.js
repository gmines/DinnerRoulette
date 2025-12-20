module.exports = {
  root: true,
  extends: ['@react-native-community', 'prettier'],
  plugins: ['prettier'],
  rules: {
    'prettier/prettier': ['warn', {
      singleQuote: true,
      trailingComma: 'all',
      bracketSpacing: false,
      bracketSameLine: true,
      arrowParens: 'avoid',
    }],
  },
};
