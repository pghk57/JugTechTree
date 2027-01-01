<script setup lang="ts">
import type { Connection, Edge, Node } from '@xyflow/vue'
import { onMounted, ref, shallowRef } from 'vue'
import { Background, Controls, MiniMap, VueFlow } from '@xyflow/vue'
import { getLayoutedElements } from '@/api/layout'
import {
  getProps,
  getTricks,
  type RecommendedEdge,
  type RequiredRoute,
  type RequiredRouteMember,
  type Prop,
  type Trick,
  getRequiredRoutes,
  getRequiredRouteMembers,
  getRecommendedEdges,
  registerRecommendedEdge,
  registerRequiredRouteMember,
  registerRequiredRoute,
} from '@/api/db'
import { useRoute } from 'vue-router'
import { convertIntoGraphElements } from '@/api/toFlowElements'
import TrickNode from './TrickNode.vue'
import RequiredRouteNode from './RequiredRouteNode.vue'

const jugProps = ref<Prop[]>()
const getPropsError = ref<string | null>()
const propCodeToId = new Map<string, number>()
const route = useRoute()
const tricks = shallowRef<Trick[]>([])
const getTricksError = shallowRef<string | null>()
const requiredRoutes = shallowRef<RequiredRoute[]>([])
const getRequiredRoutesError = shallowRef<string | null>()
const requiredRouteMembers = shallowRef<RequiredRouteMember[]>([])
const getRequiredRouteMembersError = shallowRef<string | null>()
const recommendedEdges = shallowRef<RecommendedEdge[]>([])
const getRecommendedEdgesError = shallowRef<string | null>()
const nodes = shallowRef<Node[]>([])
const edges = shallowRef<Edge[]>([])

async function loadGraph() {
  try {
    jugProps.value = await getProps()
    for (const prop of jugProps.value ?? []) {
      propCodeToId.set(prop.code, prop.id)
    }

    const propId = propCodeToId.get(String(route.params.code))
    if (propId == null) {
      getTricksError.value = 'Prop not found'
      return
    }

    tricks.value = await getTricks(propId)
  } catch (e) {
    getPropsError.value = String(e)
  }

  try {
    requiredRoutes.value = await getRequiredRoutes()
  } catch (e) {
    getRequiredRoutesError.value = String(e)
  }

  try {
    requiredRouteMembers.value = await getRequiredRouteMembers()
  } catch (e) {
    getRequiredRouteMembersError.value = String(e)
  }

  try {
    recommendedEdges.value = await getRecommendedEdges()
  } catch (e) {
    getRecommendedEdgesError.value = String(e)
  }

  const initialElements = convertIntoGraphElements(
    tricks.value,
    requiredRoutes.value,
    requiredRouteMembers.value,
    recommendedEdges.value,
  )

  const layoutedElements = getLayoutedElements(initialElements.nodes, initialElements.edges)
  nodes.value = layoutedElements.nodes
  edges.value = layoutedElements.edges
}

onMounted(loadGraph)

const edgeMode = ref('related')
const registerError = ref<string | null>()

async function onConnect(connection: Connection) {
  registerError.value = null
  if (edgeMode.value === 'related') {
    // TODO
  } else if (edgeMode.value === 'recommended') {
    try {
      await registerRecommendedEdge(Number(connection.source), Number(connection.target))
    } catch (e) {
      registerError.value = String(e)
    }
  } else if (edgeMode.value === 'required') {
    //接続元/先にrequired routeがあるかどうかで場合分け
    const isSourceRequiredRoute = connection.source.includes('required-route')
    const isTargetRequiredRoute = connection.target.includes('required-route')

    if (!isSourceRequiredRoute && isTargetRequiredRoute) {
      const routeId = Number(connection.target.split('-')[-1])
      try {
        await registerRequiredRouteMember(Number(connection.source), routeId)
      } catch (e) {
        registerError.value = String(e)
      }
    } else if (!isSourceRequiredRoute && !isTargetRequiredRoute) {
      const routeId = await registerRequiredRoute(Number(connection.target))
      try {
        await registerRequiredRouteMember(Number(connection.source), routeId)
      } catch (e) {
        registerError.value = String(e)
      }
    }
  }

  await loadGraph()
}
</script>

<template>
  <h2>Here's what all jugglers want!!</h2>
  <div style="width: 100vw; height: 100vh">
    <VueFlow :nodes="nodes" :edges="edges" @connect="onConnect">
      <template #node-trick="nodeProps">
        <TrickNode :data="nodeProps.data" />
      </template>
      <template #node-requiredRoute="nodeProps">
        <RequiredRouteNode :data="nodeProps.data" />
      </template>
      <Controls />
      <MiniMap />
      <Background variant="dots" :gap="12" :size="1" bg-color="white" />
    </VueFlow>
  </div>

  <button @click="edgeMode = 'required'">required</button> <br />
  <button @click="edgeMode = 'recommended'">recommend</button> <br />
  <button @click="edgeMode = 'related'">related</button>
  <p>edgeMode: {{ edgeMode }}</p>
  <p>registerError: {{ registerError }}</p>

  <p>{{ getTricksError != null ? getTricksError : 'succeeded to getTricks' }}</p>
  <p>requiredRoutes: {{ requiredRoutes }}</p>
  <p>requiredRouteMemberes: {{ requiredRouteMembers }}</p>
  <p>recommendedEdges: {{ recommendedEdges }}</p>
  <p>edges: {{ edges }}</p>
</template>

<style>
@import '@xyflow/vue/style.css';
</style>
