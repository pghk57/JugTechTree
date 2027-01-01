<script setup lang="ts">
import { Handle, Position } from '@xyflow/vue'

defineProps<{ data: Record<string, unknown> }>()
</script>

<template>
  <div class="required-route-node">
    {{ $props.data.label }}
    <Handle type="source" :position="Position.Top" :style="{ backgroundColor: '#FF0000' }" />
    <Handle type="target" :position="Position.Bottom" :style="{ backgroundColor: '#0000FF' }" />
  </div>
</template>

<style>
.required-route-node {
  border: 1px solid gray;
  background: black;
  height: 100%;
  box-sizing: border-box;
  display: grid;
  place-items: center;
  font-size: smaller;
  color: white;
  border-radius: 1em;
}
</style>
