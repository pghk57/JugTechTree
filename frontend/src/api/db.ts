export type Prop = {
  id: number
  prop_name: string
  code: string
}

export async function getProps(): Promise<Prop[]> {
  const res = await fetch('/api/props')
  if (!res.ok) throw new Error(`HTTP${res.status}`)
  return res.json()
}

export type Trick = {
  id: number
  name: string
  code: string
  prop_id: number
  created_at: string
  updated_at: string
}

export async function getTricks(prop_id: number): Promise<Trick[]> {
  const params = new URLSearchParams({ prop_id: String(prop_id) })
  const res = await fetch(`/api/tricks?${params}`)
  if (!res.ok) throw new Error(`HTTP${res.status}`)
  return res.json()
}

export type RequiredRoute = {
  id: number
  goal_trick_id: number
}

export async function getRequiredRoutes(): Promise<RequiredRoute[]> {
  const res = await fetch(`/api/required-routes`)
  if (!res.ok) throw new Error(`HTTP${res.status}`)
  return res.json()
}

export async function registerRequiredRoute(goalTrickId: number): Promise<number> {
  const res = await fetch(`/api/required-route`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ goal_trick_id: goalTrickId }),
  })
  if (!res.ok) throw new Error(`HTTP${res.status}`)
  return res.json()
}

export type RequiredRouteMember = {
  route_id: number
  required_trick_id: number
}

export async function getRequiredRouteMembers(): Promise<RequiredRouteMember[]> {
  const res = await fetch(`/api/required-route-members`)
  if (!res.ok) throw new Error(`HTTP${res.status}`)
  return res.json()
}

export async function registerRequiredRouteMember(source: number, target: number): Promise<void> {
  const res = await fetch(`/api/required-route-member`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      route_id: target,
      required_trick_id: source,
    }),
  })
  if (!res.ok) throw new Error(`HTTP${res.status}`)
  return
}

export type RecommendedEdge = {
  id: number
  source_trick_id: number
  target_trick_id: number
}

export async function getRecommendedEdges(): Promise<RecommendedEdge[]> {
  const res = await fetch(`/api/recommended-edges`)
  if (!res.ok) throw new Error(`HTTP${res.status}`)
  return res.json()
}

export async function registerRecommendedEdge(source: number, target: number): Promise<void> {
  const res = await fetch(`/api/recommended-edge`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      source_trick_id: source,
      target_trick_id: target,
    }),
  })

  if (!res.ok) throw new Error(`HTTP${res.status}`)
  return
}
