import { z } from "zod";
import { AdminDtoSchema, type AdminDto } from "~/dto/adminDto";
import { AdminMapper } from "~/mapper/adminMapper";
import type { Admin } from "~/models/admin";

export const AdminService = {
    async getAdmins(): Promise<Admin[]> {
        const { $api } = useNuxtApp();
        const response = await $api<AdminDto[]>("/admin/admins");
        return z.array(AdminDtoSchema).parse(response).map(AdminMapper.toModel);
    },

    async getAdmin(id: number): Promise<Admin> {
        const { $api } = useNuxtApp();
        const response = await $api<AdminDto>(`/admin/admins/${id}`);
        return AdminMapper.toModel(AdminDtoSchema.parse(response));
    },

    async createAdmin(admin: { username: string; email: string; password: string }): Promise<Admin> {
        const { $api } = useNuxtApp();
        const response = await $api<AdminDto>("/admin/admins", {
            method: "POST",
            body: admin,
        });
        return AdminMapper.toModel(AdminDtoSchema.parse(response));
    },

    async updateAdmin(id: number, admin: { username?: string; email?: string; password?: string }): Promise<Admin> {
        const { $api } = useNuxtApp();
        const response = await $api<AdminDto>(`/admin/admins/${id}`, {
            method: "PUT",
            body: admin,
        });
        return AdminMapper.toModel(AdminDtoSchema.parse(response));
    },

    async deleteAdmin(id: number): Promise<void> {
        const { $api } = useNuxtApp();
        await $api(`/admin/admins/${id}`, {
            method: "DELETE",
        });
    },
};
