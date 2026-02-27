import React, {useCallback, useRef} from 'react';
import {getStickerImageUrl, getStickerSoundUrl} from '../api';

interface StickerPostProps {
    post: {
        props?: {
            sticker_id?: string;
            sticker_name?: string;
            has_sound?: boolean;
        };
    };
}

const styles: Record<string, React.CSSProperties> = {
    container: {
        display: 'inline-block',
        padding: 4,
        cursor: 'pointer',
        position: 'relative',
    },
    image: {
        maxWidth: 200,
        maxHeight: 200,
        display: 'block',
        borderRadius: 4,
    },
    soundIcon: {
        position: 'absolute',
        bottom: 8,
        right: 8,
        fontSize: 14,
        backgroundColor: 'rgba(0, 0, 0, 0.5)',
        color: '#fff',
        borderRadius: '50%',
        width: 24,
        height: 24,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        pointerEvents: 'none',
    },
};

const StickerPost: React.FC<StickerPostProps> = ({post}) => {
    const stickerId = post.props?.sticker_id;
    const stickerName = post.props?.sticker_name || 'Sticker';
    const hasSound = post.props?.has_sound === true;
    const imgRef = useRef<HTMLImageElement>(null);
    const audioRef = useRef<HTMLAudioElement | null>(null);

    const handleMouseEnter = useCallback(() => {
        if (!imgRef.current || !stickerId) return;
        // Force browser to re-fetch and replay APNG by resetting src with a cache-busting param
        const baseUrl = getStickerImageUrl(stickerId);
        imgRef.current.src = baseUrl + '?t=' + Date.now();

        // Play sound if available
        if (hasSound) {
            if (audioRef.current) {
                audioRef.current.pause();
                audioRef.current = null;
            }
            const audio = new Audio(getStickerSoundUrl(stickerId));
            audio.volume = 0.5;
            audio.play().catch(() => {});
            audioRef.current = audio;
        }
    }, [stickerId, hasSound]);

    const handleMouseLeave = useCallback(() => {
        if (audioRef.current) {
            audioRef.current.pause();
            audioRef.current = null;
        }
    }, []);

    if (!stickerId) {
        return null;
    }

    return (
        <div
            style={styles.container}
            onMouseEnter={handleMouseEnter}
            onMouseLeave={handleMouseLeave}
        >
            <img
                ref={imgRef}
                src={getStickerImageUrl(stickerId)}
                alt={stickerName}
                style={styles.image}
            />
            {hasSound && (
                <span style={styles.soundIcon} title="Has sound">
                    &#x1f50a;
                </span>
            )}
        </div>
    );
};

export default StickerPost;
