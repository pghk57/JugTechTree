import { type Edge, type Node } from '@xyflow/vue'
import type { RecommendedEdge, RequiredRoute, RequiredRouteMember, Trick } from './db'

export function convertData(tricks: Trick[]) {
  //  { "id": number, "name": string, "prop_id": number, "code": string, "created_at": string, "updated_at": string }
  //  { id: 'diabolo', data: { label: 'ディアボロ' }, position: { x: 0, y: 0 } }
  const nodes: Node[] = []

  tricks.forEach((trick) => {
    nodes.push({
      id: String(trick.id),
      data: { label: trick.name + String(trick.id), code: trick.code },
      position: { x: 0, y: 0 },
    })
  })
  return nodes
}

export function convertIntoGraphElements(
  tricks: Trick[],
  requiredRoutes: RequiredRoute[],
  requiredRouteMembers: RequiredRouteMember[],
  recommendedEdges: RecommendedEdge[],
) {
  const nodes: Node[] = []
  const edges: Edge[] = []

  tricks.forEach((trick) => {
    nodes.push({
      id: String(trick.id),
      type: 'trick',
      data: { label: trick.name + String(trick.id), code: trick.code },
      position: { x: 0, y: 0 },
    })
  })

  requiredRoutes.forEach((requiredRoute) => {
    nodes.push({
      id: 'required-route-' + String(requiredRoute.id),
      type: 'requiredRoute',
      data: { label: 'required-route-' + String(requiredRoute.id), code: 'route' },
      position: { x: 0, y: 0 },
    })
    edges.push({
      id: 'from-required-route-' + String(requiredRoute.id),
      source: 'required-route-' + String(requiredRoute.id),
      target: String(requiredRoute.goal_trick_id),
      style: {
        stroke: '#FF0000',
      },
    })
  })

  requiredRouteMembers.forEach((requiredRouteMember) => {
    //{ id: '', source: '', target: '', type: 'bezier', style: { stroke: '#FF0000', strokeWidth: 2 }, markerEnd: { type: MarkerType.ArrowClosed, color: '#FF0000', } },
    edges.push({
      id:
        'to-required-route-' +
        String(requiredRouteMember.route_id) +
        '-' +
        String(requiredRouteMember.required_trick_id),
      source: String(requiredRouteMember.required_trick_id),
      target: 'required-route-' + String(requiredRouteMember.route_id),
      style: {
        stroke: '#FF0000',
      },
    })
  })

  recommendedEdges.forEach((recommendedEdge) => {
    edges.push({
      id: 'recommended-' + String(recommendedEdge.id),
      source: String(recommendedEdge.source_trick_id),
      target: String(recommendedEdge.target_trick_id),
      style: {
        stroke: '#0000FF',
      },
    })
  })

  return { nodes: nodes, edges: edges }
}
