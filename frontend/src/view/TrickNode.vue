<script setup lang="ts">
import { Handle, Position } from '@xyflow/vue'

defineProps<{ data: Record<string, unknown> }>()
</script>

<template>
  <div class="trick-node">
    {{ $props.data.label }}
    <Handle type="source" :position="Position.Top" :style="{ backgroundColor: '#FF0000' }" />
    <Handle type="target" :position="Position.Bottom" :style="{ backgroundColor: '#0000FF' }" />
  </div>
</template>

<style>
.trick-node {
  border: 1px solid black;
  background: #ffffff;
  height: 100%;
  box-sizing: border-box;
  display: grid;
  place-items: center;
  font-size: smaller;
  border-radius: 1em;
}
</style>
