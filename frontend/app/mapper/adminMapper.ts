import type { Admin } from "~/models/admin";
import type { AdminDto } from "~/dto/adminDto";

export class AdminMapper {
    static toModel(dto: AdminDto): Admin {
        return {
            id: dto.id,
            ulid: dto.ulid,
            username: dto.username,
            email: dto.email,
            createdAt: new Date(dto.created_at),
            updatedAt: new Date(dto.updated_at),
            deletedAt: dto.deleted_at ? new Date(dto.deleted_at) : null,
        };
    }

    static toDto(model: Admin): AdminDto {
        return {
            id: model.id,
            ulid: model.ulid,
            username: model.username,
            email: model.email,
            created_at: model.createdAt.toISOString(),
            updated_at: model.updatedAt.toISOString(),
            deleted_at: model.deletedAt ? model.deletedAt.toISOString() : null,
        };
    }
}
