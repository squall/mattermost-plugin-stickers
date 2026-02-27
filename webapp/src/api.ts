import {Sticker, StickerPack} from './types';

const PLUGIN_API_BASE = '/plugins/com.github.mattermost-plugin-stickers/api/v1';

async function doFetch<T>(url: string, options?: RequestInit): Promise<T> {
    const resp = await fetch(url, {
        credentials: 'same-origin',
        headers: {
            'Content-Type': 'application/json',
            'X-Requested-With': 'XMLHttpRequest',
        },
        ...options,
    });
    if (!resp.ok) {
        const text = await resp.text();
        throw new Error(text || resp.statusText);
    }
    return resp.json();
}

export async function fetchPacks(): Promise<StickerPack[]> {
    return doFetch<StickerPack[]>(`${PLUGIN_API_BASE}/packs`);
}

export async function createPack(name: string, isGlobal: boolean): Promise<StickerPack> {
    return doFetch<StickerPack>(`${PLUGIN_API_BASE}/packs`, {
        method: 'POST',
        body: JSON.stringify({name, is_global: isGlobal}),
    });
}

export async function deletePack(packId: string): Promise<void> {
    const resp = await fetch(`${PLUGIN_API_BASE}/packs/${packId}`, {
        method: 'DELETE',
        credentials: 'same-origin',
        headers: {
            'X-Requested-With': 'XMLHttpRequest',
        },
    });
    if (!resp.ok) {
        const text = await resp.text();
        throw new Error(text || resp.statusText);
    }
}

export async function fetchPackStickers(packId: string): Promise<Sticker[]> {
    return doFetch<Sticker[]>(`${PLUGIN_API_BASE}/packs/${packId}/stickers`);
}

export async function uploadSticker(packId: string, file: File, name: string): Promise<Sticker> {
    const formData = new FormData();
    formData.append('sticker', file);
    formData.append('name', name);

    const resp = await fetch(`${PLUGIN_API_BASE}/packs/${packId}/stickers`, {
        method: 'POST',
        credentials: 'same-origin',
        headers: {
            'X-Requested-With': 'XMLHttpRequest',
        },
        body: formData,
    });
    if (!resp.ok) {
        const text = await resp.text();
        throw new Error(text || resp.statusText);
    }
    return resp.json();
}

export async function deleteSticker(stickerId: string): Promise<void> {
    const resp = await fetch(`${PLUGIN_API_BASE}/stickers/${stickerId}`, {
        method: 'DELETE',
        credentials: 'same-origin',
        headers: {
            'X-Requested-With': 'XMLHttpRequest',
        },
    });
    if (!resp.ok) {
        const text = await resp.text();
        throw new Error(text || resp.statusText);
    }
}

export async function sendSticker(stickerId: string, channelId: string): Promise<void> {
    const resp = await fetch(`${PLUGIN_API_BASE}/stickers/${stickerId}/send`, {
        method: 'POST',
        credentials: 'same-origin',
        headers: {
            'Content-Type': 'application/json',
            'X-Requested-With': 'XMLHttpRequest',
        },
        body: JSON.stringify({channel_id: channelId}),
    });
    if (!resp.ok) {
        const text = await resp.text();
        throw new Error(text || resp.statusText);
    }
}

export async function fetchRecentStickers(): Promise<Sticker[]> {
    return doFetch<Sticker[]>(`${PLUGIN_API_BASE}/recent`);
}

export function getStickerImageUrl(stickerId: string): string {
    return `${PLUGIN_API_BASE}/stickers/${stickerId}/image`;
}

export function getStickerSoundUrl(stickerId: string): string {
    return `${PLUGIN_API_BASE}/stickers/${stickerId}/sound`;
}

export async function importPack(file: File, isGlobal: boolean): Promise<StickerPack> {
    const formData = new FormData();
    formData.append('zip', file);
    formData.append('is_global', isGlobal ? 'true' : 'false');

    const resp = await fetch(`${PLUGIN_API_BASE}/packs/import`, {
        method: 'POST',
        credentials: 'same-origin',
        headers: {
            'X-Requested-With': 'XMLHttpRequest',
        },
        body: formData,
    });
    if (!resp.ok) {
        const text = await resp.text();
        throw new Error(text || resp.statusText);
    }
    return resp.json();
}
