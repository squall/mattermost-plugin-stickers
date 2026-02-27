import React, {useCallback, useRef} from 'react';
import {useSelector, useDispatch} from 'react-redux';
import {getCurrentPackStickers, getCurrentPackId, isLoading, getCurrentChannelId} from '../selectors';
import {sendStickerAction, deleteStickerAction} from '../actions';
import {getStickerImageUrl, getStickerSoundUrl} from '../api';
import {Sticker} from '../types';

const styles: Record<string, React.CSSProperties> = {
    container: {
        flex: 1,
        padding: 8,
        overflowY: 'auto',
    },
    grid: {
        display: 'grid',
        gridTemplateColumns: 'repeat(3, 1fr)',
        gap: 8,
    },
    stickerCell: {
        position: 'relative',
        paddingBottom: '100%',
        cursor: 'pointer',
        borderRadius: 4,
        overflow: 'hidden',
        backgroundColor: '#f5f5f5',
    },
    stickerImg: {
        position: 'absolute',
        top: 0,
        left: 0,
        width: '100%',
        height: '100%',
        objectFit: 'contain',
        padding: 4,
    },
    loading: {
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        height: '100%',
        color: '#999',
        fontSize: 13,
    },
    empty: {
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        height: '100%',
        color: '#999',
        fontSize: 13,
        textAlign: 'center',
        padding: 16,
    },
    tooltip: {
        position: 'absolute',
        bottom: 0,
        left: 0,
        right: 0,
        backgroundColor: 'rgba(0,0,0,0.7)',
        color: '#fff',
        fontSize: 10,
        padding: '2px 4px',
        textAlign: 'center',
        whiteSpace: 'nowrap',
        overflow: 'hidden',
        textOverflow: 'ellipsis',
    },
};

const soundIconStyle: React.CSSProperties = {
    position: 'absolute',
    top: 4,
    right: 4,
    fontSize: 10,
    backgroundColor: 'rgba(0, 0, 0, 0.5)',
    color: '#fff',
    borderRadius: '50%',
    width: 16,
    height: 16,
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    pointerEvents: 'none',
};

const deleteBtnStyle: React.CSSProperties = {
    position: 'absolute',
    top: 2,
    left: 2,
    width: 18,
    height: 18,
    borderRadius: '50%',
    backgroundColor: 'rgba(0, 0, 0, 0.6)',
    color: '#fff',
    border: 'none',
    fontSize: 12,
    lineHeight: '18px',
    textAlign: 'center',
    cursor: 'pointer',
    padding: 0,
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    zIndex: 2,
};

const StickerCell: React.FC<{sticker: Sticker; onSend: (id: string) => void; onDelete?: (id: string) => void}> = ({sticker, onSend, onDelete}) => {
    const [hovered, setHovered] = React.useState(false);
    const audioRef = useRef<HTMLAudioElement | null>(null);

    const handleMouseEnter = useCallback(() => {
        setHovered(true);
        if (sticker.has_sound) {
            if (audioRef.current) {
                audioRef.current.pause();
                audioRef.current = null;
            }
            const audio = new Audio(getStickerSoundUrl(sticker.id));
            audio.volume = 0.5;
            audio.play().catch(() => {});
            audioRef.current = audio;
        }
    }, [sticker.id, sticker.has_sound]);

    const handleMouseLeave = useCallback(() => {
        setHovered(false);
        if (audioRef.current) {
            audioRef.current.pause();
            audioRef.current = null;
        }
    }, []);

    return (
        <div
            style={styles.stickerCell}
            onClick={() => onSend(sticker.id)}
            onMouseEnter={handleMouseEnter}
            onMouseLeave={handleMouseLeave}
            title={sticker.name}
        >
            <img
                src={getStickerImageUrl(sticker.id)}
                alt={sticker.name}
                style={styles.stickerImg}
                loading="lazy"
            />
            {sticker.has_sound && (
                <span style={soundIconStyle}>&#x1f50a;</span>
            )}
            {hovered && onDelete && (
                <button
                    style={deleteBtnStyle}
                    onClick={(e) => {
                        e.stopPropagation();
                        if (window.confirm(`Delete sticker "${sticker.name}"?`)) {
                            onDelete(sticker.id);
                        }
                    }}
                    title="Delete sticker"
                >
                    &times;
                </button>
            )}
            {hovered && (
                <div style={styles.tooltip}>{sticker.name}</div>
            )}
        </div>
    );
};

const StickerGrid: React.FC = () => {
    const dispatch = useDispatch();
    const stickers = useSelector(getCurrentPackStickers);
    const currentPackId = useSelector(getCurrentPackId);
    const loading = useSelector(isLoading);
    const channelId = useSelector(getCurrentChannelId);

    const handleSend = useCallback((stickerId: string) => {
        if (channelId) {
            dispatch(sendStickerAction(stickerId, channelId) as any);
        }
    }, [dispatch, channelId]);

    const handleDelete = useCallback((stickerId: string) => {
        if (currentPackId) {
            dispatch(deleteStickerAction(stickerId, currentPackId) as any);
        }
    }, [dispatch, currentPackId]);

    if (loading) {
        return <div style={styles.loading}>Loading...</div>;
    }

    if (!stickers || stickers.length === 0) {
        return (
            <div style={styles.empty}>
                No stickers yet. Upload some to get started!
            </div>
        );
    }

    return (
        <div style={styles.container}>
            <div style={styles.grid}>
                {stickers.map((sticker) => (
                    <StickerCell
                        key={sticker.id}
                        sticker={sticker}
                        onSend={handleSend}
                        onDelete={currentPackId ? handleDelete : undefined}
                    />
                ))}
            </div>
        </div>
    );
};

export default StickerGrid;
