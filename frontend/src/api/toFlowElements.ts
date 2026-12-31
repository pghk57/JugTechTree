import { type Node } from '@xyflow/vue'
import type { Trick } from './db'


export function convertTrickData(tricks: Trick[]) {
  //  { "id": number, "name": string, "prop_id": number, "code": string, "created_at": string, "updated_at": string }
  //  { id: 'diabolo', data: { label: 'ディアボロ' }, position: { x: 0, y: 0 } }
  const nodes: Node[] = []

  tricks.forEach((trick) => {
    nodes.push({
      id: trick.code,
      data: { label: trick.name },
      position: { x: 0, y: 0 },
    })
  })
  return nodes
}
