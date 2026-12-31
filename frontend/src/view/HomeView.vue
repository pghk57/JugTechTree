<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { fetchHealth, type Health } from '@/api/health'
import { getProps, type Prop } from '@/api/db'

const health = ref<Health>()
const fetchHealthError = ref<string | null>(null)

onMounted(async () => {
  try {
    health.value = await fetchHealth()
  } catch (e) {
    fetchHealthError.value = String(e)
  }
})

const props = ref<Prop[]>()
const getPropsError = ref<string | null>(null)

onMounted(async () => {
  try {
    props.value = await getProps()
  } catch (e) {
    getPropsError.value = String(e)
  }
})
</script>

<template>
  <h1>You did it!</h1>
  <p>
    Visit <a href="https://vuejs.org/" target="_blank" rel="noopener">vuejs.org</a> to read the
    documentation
  </p>

  <p>health check : {{ health == undefined ? fetchHealthError : health.res }}</p>
  <p>click below to visit tree</p>
  <RouterLink
    v-for="prop in props"
    :key="prop.id"
    :to="{ name: 'Tree', params: { code: prop.code } }"
  >
    {{ prop.prop_name }}
    <br />
  </RouterLink>
  <p>GET /api/prop : {{ getPropsError }}</p>
</template>

<style scoped></style>
