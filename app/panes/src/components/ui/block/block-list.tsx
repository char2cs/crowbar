'use client'

import React from 'react'

import type { TListElement } from 'platejs'

import { isOrderedList } from '@platejs/list'
import type { PlateElementProps, RenderNodeWrapper } from 'platejs/react'

import { TodoLi } from '@/components/ui/todo-li'
import { TodoMarker, TodoMarkerStatic } from '@/components/ui/todo-marker'

type Marker = React.FC<PlateElementProps>

function blockList(todoMarker: Marker): RenderNodeWrapper {
  const config: Record<
    string,
    { Li: React.FC<PlateElementProps & { lineBreakBadge?: React.ReactNode }>; Marker: Marker }
  > = {
    todo: {
      Li: TodoLi,
      Marker: todoMarker,
    },
  }

  function List(props: PlateElementProps & { lineBreakBadge?: React.ReactNode }) {
    const { listStart, listStyleType } = props.element as TListElement
    const { Li, Marker } = config[listStyleType] ?? {}
    const List = isOrderedList(props.element) ? 'ol' : 'ul'

    return (
      <List className="relative m-0 p-0" style={{ listStyleType }} start={listStart}>
        {Marker && <Marker {...props} />}
        {Li ? (
          <Li {...props} />
        ) : (
          <li>
            {props.children}
            {props.lineBreakBadge}
          </li>
        )}
      </List>
    )
  }

  return (props) => {
    if (!props.element.listStyleType) return
    if (!isOrderedList(props.element)) return

    return (props) => <List {...props} />
  }
}

export const BlockList = blockList(TodoMarker)
export const BlockListStatic = blockList(TodoMarkerStatic)
