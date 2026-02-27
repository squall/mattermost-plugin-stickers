import React, {useEffect, useCallback} from 'react';
import {useSelector, useDispatch} from 'react-redux';
import {isPickerVisible, isUploadModalVisible, isImportModalVisible} from '../selectors';
import {togglePicker, showImportModal, showUploadModal} from '../actions';
import StickerPackList from './StickerPackList';
import StickerGrid from './StickerGrid';
import StickerUploadModal from './StickerUploadModal';
import StickerImportModal from './StickerImportModal';

const styles: Record<string, React.CSSProperties> = {
    overlay: {
        position: 'fixed',
        top: 0,
        left: 0,
        right: 0,
        bottom: 0,
        backgroundColor: 'rgba(0, 0, 0, 0.3)',
        zIndex: 10000,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
    },
    container: {
        width: 560,
        height: 480,
        backgroundColor: '#fff',
        borderRadius: 8,
        boxShadow: '0 4px 24px rgba(0, 0, 0, 0.15)',
        display: 'flex',
        flexDirection: 'column',
        overflow: 'hidden',
    },
    header: {
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        padding: '8px 12px',
        borderBottom: '1px solid #e0e0e0',
        backgroundColor: '#f8f8f8',
    },
    title: {
        fontWeight: 600,
        fontSize: 14,
        color: '#333',
    },
    closeBtn: {
        background: 'none',
        border: 'none',
        fontSize: 18,
        cursor: 'pointer',
        color: '#666',
        padding: '2px 6px',
        borderRadius: 4,
    },
    body: {
        display: 'flex',
        flex: 1,
        overflow: 'hidden',
    },
    footer: {
        padding: '6px 12px',
        borderTop: '1px solid #e0e0e0',
        backgroundColor: '#f8f8f8',
        display: 'flex',
        justifyContent: 'flex-end',
    },
    uploadBtn: {
        padding: '4px 12px',
        fontSize: 12,
        backgroundColor: '#166de0',
        color: '#fff',
        border: 'none',
        borderRadius: 4,
        cursor: 'pointer',
    },
    importBtn: {
        padding: '4px 12px',
        fontSize: 12,
        backgroundColor: '#06c755',
        color: '#fff',
        border: 'none',
        borderRadius: 4,
        cursor: 'pointer',
        marginRight: 8,
    },
};

const StickerPicker: React.FC = () => {
    const dispatch = useDispatch();
    const visible = useSelector(isPickerVisible);
    const uploadVisible = useSelector(isUploadModalVisible);
    const importVisible = useSelector(isImportModalVisible);

    const handleOverlayClick = useCallback((e: React.MouseEvent) => {
        if (e.target === e.currentTarget) {
            dispatch(togglePicker());
        }
    }, [dispatch]);

    useEffect(() => {
        const handleEsc = (e: KeyboardEvent) => {
            if (e.key === 'Escape' && visible) {
                dispatch(togglePicker());
            }
        };
        document.addEventListener('keydown', handleEsc);
        return () => document.removeEventListener('keydown', handleEsc);
    }, [dispatch, visible]);

    if (!visible) {
        return null;
    }

    return (
        <div style={styles.overlay} onClick={handleOverlayClick}>
            <div style={styles.container}>
                <div style={styles.header}>
                    <span style={styles.title}>Stickers</span>
                    <button
                        style={styles.closeBtn}
                        onClick={() => dispatch(togglePicker())}
                        title="Close"
                    >
                        &times;
                    </button>
                </div>
                <div style={styles.body}>
                    <StickerPackList />
                    <StickerGrid />
                </div>
                <div style={styles.footer}>
                    <button
                        style={styles.importBtn}
                        onClick={() => dispatch(showImportModal())}
                    >
                        Import Pack
                    </button>
                    <button
                        style={styles.uploadBtn}
                        onClick={() => dispatch(showUploadModal())}
                    >
                        Upload Sticker
                    </button>
                </div>
            </div>
            {uploadVisible && <StickerUploadModal />}
            {importVisible && <StickerImportModal />}
        </div>
    );
};

export default StickerPicker;
