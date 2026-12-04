<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ page: number; pageSize: number; total: number }>()
const emit = defineEmits<{ 'update:page': [value: number]; 'update:pageSize': [value: number] }>()

const pages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))

function setPage(next: number): void {
  if (next >= 1 && next <= pages.value) emit('update:page', next)
}

function changeSize(event: Event): void {
  emit('update:pageSize', Number((event.target as HTMLSelectElement).value))
}
</script>

<template>
  <nav class="pagination" aria-label="Transaction pages">
    <button type="button" class="secondary-button" :disabled="page <= 1" @click="setPage(page - 1)">
      Previous
    </button>
    <span>Page {{ page }} of {{ pages }} ({{ total }} total)</span>
    <button type="button" class="secondary-button" :disabled="page >= pages" @click="setPage(page + 1)">
      Next
    </button>
    <label for="page-size">Rows per page</label>
    <select id="page-size" :value="pageSize" @change="changeSize">
      <option :value="10">10</option>
      <option :value="20">20</option>
      <option :value="50">50</option>
    </select>
  </nav>
</template>
