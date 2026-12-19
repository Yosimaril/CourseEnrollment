<template>
    <nav v-if="totalPages >= 1" aria-label="Pagination" class="mt-4 flex flex-wrap items-center justify-end gap-2">
        <button
            type="button"
            class="inline-flex min-h-11 items-center justify-center rounded-md border border-slate-200 bg-white px-4 py-2 text-sm font-semibold text-slate-900 transition hover:border-blue-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-900 focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="currentPage <= 1"
            @click="emit('page-change', currentPage - 1)"
        >
            Previous
        </button>

        <button
            v-for="page in totalPages"
            :key="page"
            type="button"
            class="inline-flex min-h-11 min-w-11 items-center justify-center rounded-md border px-3 py-2 text-sm font-semibold transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-900 focus-visible:ring-offset-2"
            :class="
                page === currentPage
                    ? 'border-blue-900 bg-blue-900 text-white'
                    : 'border-slate-200 bg-white text-slate-900 hover:border-blue-900'
            "
            :aria-current="page === currentPage ? 'page' : undefined"
            :aria-label="`Page ${page}`"
            @click="emit('page-change', page)"
        >
            {{ page }}
        </button>

        <button
            type="button"
            class="inline-flex min-h-11 items-center justify-center rounded-md border border-slate-200 bg-white px-4 py-2 text-sm font-semibold text-slate-900 transition hover:border-blue-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-900 focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="currentPage >= totalPages"
            @click="emit('page-change', currentPage + 1)"
        >
            Next
        </button>
    </nav>
</template>

<script setup lang="ts">
defineProps<{
    currentPage: number;
    totalPages: number;
}>();

const emit = defineEmits<{
    "page-change": [page: number];
}>();
</script>
