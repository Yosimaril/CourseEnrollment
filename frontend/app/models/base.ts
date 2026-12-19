export interface BaseId {
    id: number;
}

export interface BaseUlid {
    ulid: string;
}

export interface BaseTimestamp {
    createdAt: Date;
    updatedAt: Date;
    deletedAt?: Date | null;
}
