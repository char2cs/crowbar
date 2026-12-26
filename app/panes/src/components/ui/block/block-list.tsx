'use client'

import React from 'react'

import type { TListElement } from 'platejs'

import { isOrderedList } from '@platejs/list'
import type { PlateElementProps, RenderNodeWrapper } from 'platejs/react'

import { TodoLi } from '@/components/ui/todo-li'
import { TodoMarker } from '@/components/ui/todo-marker'
import { TodoMarkerStatic } from '@/components/ui/todo-marker-static'

type Marker = React.FC<PlateElementProps>
type ListProps = PlateElementProps & { lineBreakBadge?: React.ReactNode }
type ListComponent = (props: ListProps) => React.ReactElement

function List({ todoMarker: Marker, ...props }: ListProps & { todoMarker: Marker }) {
  const { listStart, listStyleType } = props.element as TListElement
  const todo = listStyleType === 'todo'
  const Tag = isOrderedList(props.element) ? 'ol' : 'ul'

  return (
    <Tag className="relative m-0 p-0" style={{ listStyleType }} start={listStart}>
      {todo && <Marker {...props} />}
      {todo ? (
        <TodoLi {...props} />
      ) : (
        <li>
          {props.children}
          {props.lineBreakBadge}
        </li>
      )}
    </Tag>
  )
}

const InteractiveList = (props: ListProps) => <List {...props} todoMarker={TodoMarker} />
const StaticList = (props: ListProps) => <List {...props} todoMarker={TodoMarkerStatic} />

function wrapper(list: ListComponent): RenderNodeWrapper {
  return ({ element }) => (element.listStyleType && isOrderedList(element) ? list : undefined)
}

export const BlockList = wrapper(InteractiveList)
export const BlockListStatic = wrapper(StaticList)
