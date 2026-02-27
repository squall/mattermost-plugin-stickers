import React, {useEffect} from 'react';
import {useSelector, useDispatch} from 'react-redux';
import {getPacks, getCurrentPackId} from '../selectors';
import {selectPack, loadPackStickers, loadRecentStickers, deletePackAction} from '../actions';
import {StickerPack} from '../types';

const styles: Record<string, React.CSSProperties> = {
    container: {
        width: 170,
        borderRight: '1px solid #e0e0e0',
        overflowY: 'auto',
        backgroundColor: '#fafafa',
        flexShrink: 0,
    },
    item: {
        padding: '8px 10px',
        fontSize: 13,
        cursor: 'pointer',
        borderBottom: '1px solid #eee',
        whiteSpace: 'nowrap',
        overflow: 'hidden',
        textOverflow: 'ellipsis',
        color: '#333',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
    },
    itemName: {
        overflow: 'hidden',
        textOverflow: 'ellipsis',
        flex: 1,
    },
    deletePackBtn: {
        background: 'none',
        border: 'none',
        fontSize: 14,
        cursor: 'pointer',
        color: '#999',
        padding: '0 2px',
        lineHeight: 1,
        flexShrink: 0,
        marginLeft: 4,
        borderRadius: 4,
    },
    itemActive: {
        backgroundColor: '#e8f0fe',
        fontWeight: 600,
        color: '#166de0',
    },
};

const PackItem: React.FC<{
    pack: StickerPack;
    isActive: boolean;
    onSelect: (id: string) => void;
    onDelete: (id: string) => void;
}> = ({pack, isActive, onSelect, onDelete}) => {
    const [hovered, setHovered] = React.useState(false);

    return (
        <div
            style={{
                ...styles.item,
                ...(isActive ? styles.itemActive : {}),
            }}
            onClick={() => onSelect(pack.id)}
            onMouseEnter={() => setHovered(true)}
            onMouseLeave={() => setHovered(false)}
            title={pack.name}
        >
            <span style={styles.itemName}>{pack.name}</span>
            {hovered && (
                <button
                    style={styles.deletePackBtn}
                    onClick={(e) => {
                        e.stopPropagation();
                        if (window.confirm(`Delete pack "${pack.name}"?\nAll stickers in this pack will be deleted.`)) {
                            onDelete(pack.id);
                        }
                    }}
                    title="Delete pack"
                >
                    &times;
                </button>
            )}
        </div>
    );
};

const StickerPackList: React.FC = () => {
    const dispatch = useDispatch();
    const packs = useSelector(getPacks);
    const currentPackId = useSelector(getCurrentPackId);

    useEffect(() => {
        if (currentPackId) {
            dispatch(loadPackStickers(currentPackId) as any);
        } else {
            dispatch(loadRecentStickers() as any);
        }
    }, [dispatch, currentPackId]);

    const handleSelect = (packId: string | null) => {
        dispatch(selectPack(packId));
    };

    const handleDeletePack = (packId: string) => {
        dispatch(deletePackAction(packId) as any);
    };

    return (
        <div style={styles.container}>
            <div
                style={{
                    ...styles.item,
                    ...(currentPackId === null ? styles.itemActive : {}),
                }}
                onClick={() => handleSelect(null)}
            >
                <span style={styles.itemName}>Recent</span>
            </div>
            {packs.map((pack: StickerPack) => (
                <PackItem
                    key={pack.id}
                    pack={pack}
                    isActive={currentPackId === pack.id}
                    onSelect={handleSelect}
                    onDelete={handleDeletePack}
                />
            ))}
        </div>
    );
};

export default StickerPackList;
