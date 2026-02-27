export interface Sticker {
    id: string;
    pack_id: string;
    name: string;
    extension: string;
    width: number;
    height: number;
    creator_id: string;
    create_at: number;
    has_sound?: boolean;
}

export interface StickerPack {
    id: string;
    name: string;
    cover_id: string;
    is_global: boolean;
    creator_id: string;
    create_at: number;
    stickers?: Sticker[];
    has_sound?: boolean;
}

export interface PluginState {
    packs: StickerPack[];
    currentPackId: string | null;
    stickers: Record<string, Sticker[]>;
    recentStickers: Sticker[];
    pickerVisible: boolean;
    uploadModalVisible: boolean;
    importModalVisible: boolean;
    loading: boolean;
    error: string | null;
}
