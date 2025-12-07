<script setup>
import { cn } from "@/lib/utils";
import { useVModel } from "@vueuse/core"; // Assuming not installed, will skip or use manual

// Simple v-model wrapper manually
const props = defineProps({
  modelValue: [String, Number],
  class: { type: String, default: "" },
});

const emit = defineEmits(["update:modelValue"]);

const handleInput = (e) => {
  emit("update:modelValue", e.target.value);
};
</script>

<template>
  <input
    :value="modelValue"
    @input="handleInput"
    :class="cn(
      'flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50',
      props.class
    )"
  />
</template>
