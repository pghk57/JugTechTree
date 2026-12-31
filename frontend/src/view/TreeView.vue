<script setup lang="ts">
import type { Edge, Node } from '@xyflow/vue'
import { onMounted, ref, shallowRef } from 'vue'
import { Background, Controls, MiniMap, VueFlow } from '@xyflow/vue'
import { getLayoutedElements } from '@/api/layout'
import { getProps, getTricks, type Prop, type Trick } from '@/api/db'
import { useRoute } from 'vue-router'
import { convertTrickData } from '@/api/toFlowElements'

const jugProps = ref<Prop[]>()
const getPropsError = ref<string | null>()
const propCodeToId = new Map<string, number>()
const route = useRoute()
const tricks = shallowRef<Trick[]>([])
const getTricksError = shallowRef<string | null>()
const nodes = shallowRef<Node[]>([])
const edges = shallowRef<Edge[]>([])

onMounted(async () => {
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

  const initialNodes: Node[] = convertTrickData(tricks.value)
  const initialEdges: Edge[] = [
    { id: '1->2', source: '1h-idling', target: '1h-speedloop', type: 'smoothstep' },
  ]

  const layoutedElements = getLayoutedElements(initialNodes, initialEdges)
  nodes.value = layoutedElements.nodes
  edges.value = layoutedElements.edges
})
</script>

<template>
  <h2>Here's what all jugglers want!!</h2>
  <div style="width: 50vw; height: 50vh">
    <VueFlow :nodes="nodes" :edges="edges">
      <Controls />
      <MiniMap />
      <Background variant="dots" :gap="12" :size="1" />
    </VueFlow>
  </div>

  <p>{{ getTricksError != null ? getTricksError : 'succeeded to getTricks' }}</p>
  <p>{{ nodes }}</p>
</template>

<style>
@import '@xyflow/vue/style.css';
</style>
