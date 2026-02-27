import {PluginState, Sticker, StickerPack} from './types';
import {ActionTypes} from './actions';

export const initialState: PluginState = {
    packs: [],
    currentPackId: null,
    stickers: {},
    recentStickers: [],
    pickerVisible: false,
    uploadModalVisible: false,
    importModalVisible: false,
    loading: false,
    error: null,
};

interface Action {
    type: string;
    packs?: StickerPack[];
    packId?: string;
    stickerId?: string;
    stickers?: Sticker[];
    sticker?: Sticker;
    pack?: StickerPack;
    error?: string;
}

export default function reducer(state: PluginState = initialState, action: Action): PluginState {
    switch (action.type) {
    case ActionTypes.LOAD_PACKS_REQUEST:
        return {...state, loading: true, error: null};
    case ActionTypes.LOAD_PACKS_SUCCESS:
        return {...state, loading: false, packs: action.packs || []};
    case ActionTypes.LOAD_PACKS_FAILURE:
        return {...state, loading: false, error: action.error || 'Failed to load packs'};
    case ActionTypes.LOAD_STICKERS_REQUEST:
        return {...state, loading: true, error: null};
    case ActionTypes.LOAD_STICKERS_SUCCESS:
        return {
            ...state,
            loading: false,
            stickers: {
                ...state.stickers,
                [action.packId!]: action.stickers || [],
            },
        };
    case ActionTypes.LOAD_STICKERS_FAILURE:
        return {...state, loading: false, error: action.error || 'Failed to load stickers'};
    case ActionTypes.LOAD_RECENT_SUCCESS:
        return {...state, recentStickers: action.stickers || []};
    case ActionTypes.SELECT_PACK:
        return {...state, currentPackId: action.packId || null};
    case ActionTypes.TOGGLE_PICKER:
        return {...state, pickerVisible: !state.pickerVisible, error: null};
    case ActionTypes.SHOW_UPLOAD_MODAL:
        return {...state, uploadModalVisible: true};
    case ActionTypes.HIDE_UPLOAD_MODAL:
        return {...state, uploadModalVisible: false};
    case ActionTypes.SHOW_IMPORT_MODAL:
        return {...state, importModalVisible: true};
    case ActionTypes.HIDE_IMPORT_MODAL:
        return {...state, importModalVisible: false};
    case ActionTypes.UPLOAD_STICKER_SUCCESS: {
        const packId = action.packId!;
        const existing = state.stickers[packId] || [];
        return {
            ...state,
            stickers: {
                ...state.stickers,
                [packId]: [...existing, action.sticker!],
            },
        };
    }
    case ActionTypes.CREATE_PACK_SUCCESS:
        return {...state, packs: [...state.packs, action.pack!]};
    case ActionTypes.IMPORT_PACK_SUCCESS:
        return {...state, packs: [...state.packs, action.pack!]};
    case ActionTypes.DELETE_PACK_SUCCESS: {
        const deletedPackId = action.packId!;
        const {[deletedPackId]: _, ...remainingStickers} = state.stickers;
        return {
            ...state,
            packs: state.packs.filter((p) => p.id !== deletedPackId),
            stickers: remainingStickers,
            currentPackId: state.currentPackId === deletedPackId ? null : state.currentPackId,
        };
    }
    case ActionTypes.DELETE_STICKER_SUCCESS: {
        const packId = action.packId!;
        const stickerIdToDelete = action.stickerId!;
        const packStickers = state.stickers[packId] || [];
        return {
            ...state,
            stickers: {
                ...state.stickers,
                [packId]: packStickers.filter((s) => s.id !== stickerIdToDelete),
            },
        };
    }
    case ActionTypes.SET_ERROR:
        return {...state, error: action.error || null};
    default:
        return state;
    }
}
