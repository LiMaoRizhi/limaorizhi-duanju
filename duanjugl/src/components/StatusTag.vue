<script setup lang="ts">
import { computed } from 'vue'
import { dictLabel, dictType, type DictItem } from '@/utils/dict'

const props = defineProps<{
  dict: DictItem[]
  value: number
}>()

const label = computed(() => dictLabel(props.dict, props.value))
const type = computed(() => dictType(props.dict, props.value))
</script>

<template>
  <ElTag :type="type" size="small" effect="light" round>{{ label }}</ElTag>
</template>
