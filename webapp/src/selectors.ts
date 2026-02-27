import {PluginState} from './types';
import {initialState} from './reducers';

const PLUGIN_STATE_KEY = 'plugins-com.github.mattermost-plugin-stickers';

export const getPluginState = (state: any): PluginState =>
    state[PLUGIN_STATE_KEY] || initialState;

export const getPacks = (state: any) => getPluginState(state).packs;

export const getCurrentPackId = (state: any) => getPluginState(state).currentPackId;

export const getStickersForPack = (state: any, packId: string) =>
    getPluginState(state).stickers[packId] || [];

export const getCurrentPackStickers = (state: any) => {
    const pluginState = getPluginState(state);
    if (!pluginState.currentPackId) {
        return pluginState.recentStickers;
    }
    return pluginState.stickers[pluginState.currentPackId] || [];
};

export const getRecentStickers = (state: any) => getPluginState(state).recentStickers;

export const isPickerVisible = (state: any) => getPluginState(state).pickerVisible;

export const isUploadModalVisible = (state: any) => getPluginState(state).uploadModalVisible;

export const isImportModalVisible = (state: any) => getPluginState(state).importModalVisible;

export const isLoading = (state: any) => getPluginState(state).loading;

export const getError = (state: any) => getPluginState(state).error;

export const getCurrentChannelId = (state: any): string =>
    state.entities?.channels?.currentChannelId || '';
