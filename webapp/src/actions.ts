import {Sticker, StickerPack} from './types';
import * as api from './api';

export const ACTION_PREFIX = 'PLUGIN_STICKERS_';

export const ActionTypes = {
    LOAD_PACKS_REQUEST: `${ACTION_PREFIX}LOAD_PACKS_REQUEST`,
    LOAD_PACKS_SUCCESS: `${ACTION_PREFIX}LOAD_PACKS_SUCCESS`,
    LOAD_PACKS_FAILURE: `${ACTION_PREFIX}LOAD_PACKS_FAILURE`,
    LOAD_STICKERS_REQUEST: `${ACTION_PREFIX}LOAD_STICKERS_REQUEST`,
    LOAD_STICKERS_SUCCESS: `${ACTION_PREFIX}LOAD_STICKERS_SUCCESS`,
    LOAD_STICKERS_FAILURE: `${ACTION_PREFIX}LOAD_STICKERS_FAILURE`,
    LOAD_RECENT_SUCCESS: `${ACTION_PREFIX}LOAD_RECENT_SUCCESS`,
    SELECT_PACK: `${ACTION_PREFIX}SELECT_PACK`,
    TOGGLE_PICKER: `${ACTION_PREFIX}TOGGLE_PICKER`,
    SHOW_UPLOAD_MODAL: `${ACTION_PREFIX}SHOW_UPLOAD_MODAL`,
    HIDE_UPLOAD_MODAL: `${ACTION_PREFIX}HIDE_UPLOAD_MODAL`,
    SHOW_IMPORT_MODAL: `${ACTION_PREFIX}SHOW_IMPORT_MODAL`,
    HIDE_IMPORT_MODAL: `${ACTION_PREFIX}HIDE_IMPORT_MODAL`,
    UPLOAD_STICKER_SUCCESS: `${ACTION_PREFIX}UPLOAD_STICKER_SUCCESS`,
    CREATE_PACK_SUCCESS: `${ACTION_PREFIX}CREATE_PACK_SUCCESS`,
    IMPORT_PACK_SUCCESS: `${ACTION_PREFIX}IMPORT_PACK_SUCCESS`,
    DELETE_PACK_SUCCESS: `${ACTION_PREFIX}DELETE_PACK_SUCCESS`,
    DELETE_STICKER_SUCCESS: `${ACTION_PREFIX}DELETE_STICKER_SUCCESS`,
    SET_ERROR: `${ACTION_PREFIX}SET_ERROR`,
} as const;

type Dispatch = (action: any) => any;
type GetState = () => any;
type ThunkAction = (dispatch: Dispatch, getState?: GetState) => Promise<void> | void;

export function loadPacks() {
    return async (dispatch: Dispatch) => {
        dispatch({type: ActionTypes.LOAD_PACKS_REQUEST});
        try {
            const packs = await api.fetchPacks();
            dispatch({type: ActionTypes.LOAD_PACKS_SUCCESS, packs});
        } catch (err: any) {
            dispatch({type: ActionTypes.LOAD_PACKS_FAILURE, error: err.message});
        }
    };
}

export function loadPackStickers(packId: string) {
    return async (dispatch: Dispatch) => {
        dispatch({type: ActionTypes.LOAD_STICKERS_REQUEST});
        try {
            const stickers = await api.fetchPackStickers(packId);
            dispatch({type: ActionTypes.LOAD_STICKERS_SUCCESS, packId, stickers});
        } catch (err: any) {
            dispatch({type: ActionTypes.LOAD_STICKERS_FAILURE, error: err.message});
        }
    };
}

export function loadRecentStickers() {
    return async (dispatch: Dispatch) => {
        try {
            const stickers = await api.fetchRecentStickers();
            dispatch({type: ActionTypes.LOAD_RECENT_SUCCESS, stickers});
        } catch (_err: any) {
            // silently fail for recent stickers
        }
    };
}

export function selectPack(packId: string | null) {
    return {type: ActionTypes.SELECT_PACK, packId};
}

export function sendStickerAction(stickerId: string, channelId: string) {
    return async (dispatch: Dispatch) => {
        try {
            await api.sendSticker(stickerId, channelId);
            dispatch({type: ActionTypes.TOGGLE_PICKER});
        } catch (err: any) {
            dispatch({type: ActionTypes.SET_ERROR, error: err.message});
        }
    };
}

export function togglePicker() {
    return {type: ActionTypes.TOGGLE_PICKER};
}

export function showUploadModal() {
    return {type: ActionTypes.SHOW_UPLOAD_MODAL};
}

export function hideUploadModal() {
    return {type: ActionTypes.HIDE_UPLOAD_MODAL};
}

export function uploadStickerAction(packId: string, file: File, name: string) {
    return async (dispatch: Dispatch) => {
        try {
            const sticker = await api.uploadSticker(packId, file, name);
            dispatch({type: ActionTypes.UPLOAD_STICKER_SUCCESS, packId, sticker});
            dispatch(hideUploadModal());
        } catch (err: any) {
            dispatch({type: ActionTypes.SET_ERROR, error: err.message});
        }
    };
}

export function createPackAction(name: string, isGlobal: boolean) {
    return async (dispatch: Dispatch) => {
        try {
            const pack = await api.createPack(name, isGlobal);
            dispatch({type: ActionTypes.CREATE_PACK_SUCCESS, pack});
        } catch (err: any) {
            dispatch({type: ActionTypes.SET_ERROR, error: err.message});
        }
    };
}

export function showImportModal() {
    return {type: ActionTypes.SHOW_IMPORT_MODAL};
}

export function hideImportModal() {
    return {type: ActionTypes.HIDE_IMPORT_MODAL};
}

export function deletePackAction(packId: string) {
    return async (dispatch: Dispatch) => {
        try {
            await api.deletePack(packId);
            dispatch({type: ActionTypes.DELETE_PACK_SUCCESS, packId});
        } catch (err: any) {
            dispatch({type: ActionTypes.SET_ERROR, error: err.message});
        }
    };
}

export function deleteStickerAction(stickerId: string, packId: string) {
    return async (dispatch: Dispatch) => {
        try {
            await api.deleteSticker(stickerId);
            dispatch({type: ActionTypes.DELETE_STICKER_SUCCESS, stickerId, packId});
        } catch (err: any) {
            dispatch({type: ActionTypes.SET_ERROR, error: err.message});
        }
    };
}

export function importPackAction(file: File, isGlobal: boolean) {
    return async (dispatch: Dispatch) => {
        try {
            const pack = await api.importPack(file, isGlobal);
            dispatch({type: ActionTypes.IMPORT_PACK_SUCCESS, pack});
            dispatch(hideImportModal());
            dispatch(loadPacks() as any);
        } catch (err: any) {
            dispatch({type: ActionTypes.SET_ERROR, error: err.message});
        }
    };
}
