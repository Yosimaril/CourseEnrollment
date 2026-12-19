export interface BaseId {
    id: string;
}

export interface BaseUlid {
    ulid: string;
}

export interface BaseTimestamp {
    createdAt: Date;
    updatedAt: Date;
    deletedAt?: Date | null;
}
