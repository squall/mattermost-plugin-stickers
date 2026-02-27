import React from 'react';
import reducer from './reducers';
import {togglePicker, loadPacks, loadRecentStickers} from './actions';
import StickerPicker from './components/StickerPicker';
import StickerPost from './components/StickerPost';

export default class StickerPlugin {
    private unregisterComponents: (() => void)[] = [];

    initialize(registry: any, store: any) {
        // Register channel header button
        const {id: headerButtonId} = registry.registerChannelHeaderButtonAction(
            () => React.createElement('span', {style: {fontSize: '18px'}}, '\uD83D\uDE00'),
            () => {
                store.dispatch(togglePicker());
                store.dispatch(loadPacks() as any);
                store.dispatch(loadRecentStickers() as any);
            },
            'Stickers',
            'Send a sticker',
        );
        this.unregisterComponents.push(() => {
            try {
                registry.unregisterComponent(headerButtonId);
            } catch (_e) {
                // ignore
            }
        });

        // Register custom post type for stickers
        registry.registerPostTypeComponent('custom_sticker', StickerPost);

        // Register root component (picker overlay)
        registry.registerRootComponent(StickerPicker);

        // Register reducer
        registry.registerReducer(reducer);

        // Intercept /sticker with no args to open picker directly
        registry.registerSlashCommandWillBePostedHook((message: string, _contextArgs: any) => {
            const trimmed = message.trim();
            if (trimmed === '/sticker') {
                store.dispatch(togglePicker());
                store.dispatch(loadPacks() as any);
                store.dispatch(loadRecentStickers() as any);
                return {};
            }
            return {message, args: _contextArgs};
        });
    }

    uninitialize() {
        for (const unregister of this.unregisterComponents) {
            unregister();
        }
        this.unregisterComponents = [];
    }
}
