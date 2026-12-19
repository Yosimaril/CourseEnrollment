export const CoursePlanItemService = {
    async addToPickedCourses(courseId: string) {
        const { $api } = useNuxtApp();
        return await $api("/student/picked-courses", {
            method: "POST",
            body: {
                course_id: courseId,
            },
        });
    },

    async removeFromPickedCourses(courseId: string) {
        const { $api } = useNuxtApp();
        return await $api(`/student/picked-courses/${courseId}`, {
            method: "DELETE",
        });
    },
};
