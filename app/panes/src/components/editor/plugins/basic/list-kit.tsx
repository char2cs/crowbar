'use client'

import { BulletedListRules, isOrderedList, OrderedListRules, TaskListRules } from '@platejs/list'
import { ListPlugin } from '@platejs/list/react'
import { KEYS } from 'platejs'

import { IndentKit } from '@/components/editor/plugins/basic/indent-kit'
import { BlockList, BlockListStatic } from '@/components/ui/block/block-list'

const listPlugin = ListPlugin.configure({
  inputRules: [
    BulletedListRules.markdown({ variant: '-' }),
    BulletedListRules.markdown({ variant: '*' }),
    OrderedListRules.markdown({ variant: '.' }),
    OrderedListRules.markdown({ variant: ')' }),
    TaskListRules.markdown({ checked: false }),
    TaskListRules.markdown({ checked: true }),
  ],
  inject: {
    nodeProps: {
      nodeKey: KEYS.listType,
      query: ({ nodeProps }) => {
        const element = nodeProps.element

        return !!element?.listStyleType && !isOrderedList(element)
      },
      transformProps: ({ props }) => ({
        ...props,
        role: 'listitem',
        style: {
          ...props.style,
          display: 'list-item',
        },
      }),
    },
    targetPlugins: [
      ...KEYS.heading,
      KEYS.p,
      KEYS.blockquote,
      KEYS.codeBlock,
      KEYS.toggle,
      KEYS.img,
    ],
  },
})

export const ListKit = [...IndentKit, listPlugin.extend({ render: { belowNodes: BlockList } })]

export const ListPluginStatic = listPlugin.extend({
  render: { belowNodes: BlockListStatic },
})
