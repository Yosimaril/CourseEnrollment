<template>
    <search class="mt-6">
        <form class="flex flex-col gap-3 sm:flex-row sm:items-center" @submit.prevent="emit('search')">
            <label :for="inputId" class="sr-only">{{ label }}</label>
            <input
                :id="inputId"
                :value="modelValue"
                type="search"
                :placeholder="placeholder"
                autocorrect="off"
                autocapitalize="none"
                spellcheck="false"
                enterkeyhint="search"
                class="min-h-11 w-full flex-1 rounded-md border border-slate-200 bg-slate-100 px-4 py-2 text-slate-900 outline-none transition focus:border-blue-900 focus-visible:ring-2 focus-visible:ring-blue-900/30"
                @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)"
            />
            <button
                type="submit"
                class="inline-flex min-h-11 items-center justify-center rounded-md bg-blue-900 px-5 py-2 font-semibold text-white transition hover:bg-blue-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-900 focus-visible:ring-offset-2"
            >
                Search
            </button>
        </form>
    </search>
</template>

<script setup lang="ts">
const props = withDefaults(
    defineProps<{
        modelValue: string;
        label: string;
        placeholder?: string;
        inputId?: string;
    }>(),
    {
        placeholder: "Search...",
        inputId: "search-query",
    },
);

const emit = defineEmits<{
    "update:modelValue": [value: string];
    search: [];
}>();
</script>
