import type { ReactDoctorConfig } from 'react-doctor/api'

export default {
  ignore: {
    files: ['dist-panes/**'],
    overrides: [
      {
        files: ['src/entries/chat.tsx', 'src/entries/console.tsx', 'src/entries/editor.tsx'],
        rules: ['deslop/unused-file'],
      },
      {
        files: ['src/lib/icon-data-uri.ts'],
        rules: ['react-doctor/no-fetch-in-effect'],
      },
    ],
  },
  rules: {
    'react-doctor/no-ref-current-in-render': 'off',

    'react-doctor/no-impure-state-updater': 'off',

    'react-doctor/no-prop-callback-in-effect': 'off',
    'react-doctor/no-pass-data-to-parent': 'off',

    'react-doctor/only-export-components': 'off',
  },
} satisfies ReactDoctorConfig
