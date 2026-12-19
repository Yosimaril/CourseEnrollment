export function useSearchPagination<T>(
    items: Ref<T[]>,
    matchesQuery: (item: T, normalizedQuery: string) => boolean,
    pageSize = 15,
) {
    const searchInput = ref("");
    const appliedQuery = ref("");
    const currentPage = ref(1);

    const filteredItems = computed(() => {
        const query = appliedQuery.value.trim().toLowerCase();
        if (!query) {
            return items.value;
        }
        return items.value.filter((item) => matchesQuery(item, query));
    });

    const totalPages = computed(() => {
        if (filteredItems.value.length === 0) {
            return 0;
        }
        return Math.ceil(filteredItems.value.length / pageSize);
    });

    watch(totalPages, (nextTotal) => {
        if (nextTotal === 0) {
            currentPage.value = 1;
        } else if (currentPage.value > nextTotal) {
            currentPage.value = nextTotal;
        }
    });

    const paginatedItems = computed(() => {
        const start = (currentPage.value - 1) * pageSize;
        return filteredItems.value.slice(start, start + pageSize);
    });

    function submitSearch() {
        appliedQuery.value = searchInput.value.trim();
        currentPage.value = 1;
    }

    function goToPage(page: number) {
        if (page < 1 || page > totalPages.value) {
            return;
        }
        currentPage.value = page;
    }

    return {
        searchInput,
        appliedQuery,
        currentPage,
        filteredItems,
        totalPages,
        paginatedItems,
        submitSearch,
        goToPage,
    };
}
