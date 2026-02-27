import React, {useState, useRef, useCallback, useEffect} from 'react';
import {useSelector, useDispatch} from 'react-redux';
import {getPacks, getError} from '../selectors';
import {uploadStickerAction, hideUploadModal, loadPacks, createPackAction} from '../actions';
import {StickerPack} from '../types';

const styles: Record<string, React.CSSProperties> = {
    overlay: {
        position: 'fixed',
        top: 0,
        left: 0,
        right: 0,
        bottom: 0,
        backgroundColor: 'rgba(0, 0, 0, 0.5)',
        zIndex: 10001,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
    },
    modal: {
        width: 440,
        backgroundColor: '#fff',
        borderRadius: 8,
        boxShadow: '0 4px 24px rgba(0, 0, 0, 0.2)',
        padding: 20,
    },
    title: {
        fontSize: 18,
        fontWeight: 600,
        marginBottom: 16,
        color: '#333',
    },
    field: {
        marginBottom: 12,
    },
    label: {
        display: 'block',
        fontSize: 12,
        fontWeight: 500,
        marginBottom: 4,
        color: '#333',
    },
    select: {
        width: '100%',
        padding: '6px 8px',
        fontSize: 13,
        border: '1px solid #ccc',
        borderRadius: 4,
        backgroundColor: '#fff',
        color: '#333',
    },
    input: {
        width: '100%',
        padding: '6px 8px',
        fontSize: 13,
        border: '1px solid #ccc',
        borderRadius: 4,
        boxSizing: 'border-box' as const,
        color: '#333',
    },
    dropZone: {
        border: '2px dashed #ccc',
        borderRadius: 6,
        padding: 20,
        textAlign: 'center',
        cursor: 'pointer',
        color: '#666',
        fontSize: 13,
    },
    dropZoneActive: {
        borderColor: '#166de0',
        backgroundColor: '#f0f7ff',
    },
    preview: {
        maxWidth: 160,
        maxHeight: 160,
        display: 'block',
        margin: '8px auto 0',
        borderRadius: 4,
    },
    actions: {
        display: 'flex',
        justifyContent: 'flex-end',
        gap: 8,
        marginTop: 16,
    },
    cancelBtn: {
        padding: '6px 16px',
        fontSize: 13,
        border: '1px solid #ccc',
        borderRadius: 4,
        backgroundColor: '#fff',
        cursor: 'pointer',
        color: '#333',
    },
    uploadBtn: {
        padding: '6px 16px',
        fontSize: 13,
        border: 'none',
        borderRadius: 4,
        backgroundColor: '#166de0',
        color: '#fff',
        cursor: 'pointer',
    },
    uploadBtnDisabled: {
        opacity: 0.5,
        cursor: 'not-allowed',
    },
    error: {
        color: '#d32f2f',
        fontSize: 12,
        marginTop: 8,
    },
    newPackRow: {
        display: 'flex',
        gap: 6,
        marginTop: 6,
    },
    newPackInput: {
        flex: 1,
        padding: '6px 8px',
        fontSize: 13,
        border: '1px solid #ccc',
        borderRadius: 4,
        boxSizing: 'border-box' as const,
    },
    newPackBtn: {
        padding: '6px 12px',
        fontSize: 12,
        border: 'none',
        borderRadius: 4,
        backgroundColor: '#166de0',
        color: '#fff',
        cursor: 'pointer',
        whiteSpace: 'nowrap',
    },
    hint: {
        fontSize: 11,
        color: '#999',
        marginTop: 4,
    },
};

const StickerUploadModal: React.FC = () => {
    const dispatch = useDispatch();
    const packs = useSelector(getPacks);
    const error = useSelector(getError);

    const [selectedPackId, setSelectedPackId] = useState<string>('');
    const [stickerName, setStickerName] = useState('');
    const [file, setFile] = useState<File | null>(null);
    const [previewUrl, setPreviewUrl] = useState<string | null>(null);
    const [dragging, setDragging] = useState(false);
    const [newPackName, setNewPackName] = useState('');
    const [creatingPack, setCreatingPack] = useState(false);
    const fileInputRef = useRef<HTMLInputElement>(null);

    // Load packs on mount
    useEffect(() => {
        dispatch(loadPacks() as any);
    }, [dispatch]);

    // Auto-select first pack when packs load
    useEffect(() => {
        if (packs.length > 0 && !selectedPackId) {
            setSelectedPackId(packs[0].id);
        }
    }, [packs, selectedPackId]);

    const handleFileSelect = useCallback((selectedFile: File) => {
        setFile(selectedFile);
        if (!stickerName) {
            const nameWithoutExt = selectedFile.name.replace(/\.[^.]+$/, '');
            setStickerName(nameWithoutExt);
        }
        const reader = new FileReader();
        reader.onload = (e) => {
            setPreviewUrl(e.target?.result as string);
        };
        reader.readAsDataURL(selectedFile);
    }, [stickerName]);

    const handleDrop = useCallback((e: React.DragEvent) => {
        e.preventDefault();
        setDragging(false);
        const droppedFile = e.dataTransfer.files[0];
        if (droppedFile) {
            handleFileSelect(droppedFile);
        }
    }, [handleFileSelect]);

    const handleUpload = useCallback(() => {
        if (file && selectedPackId && stickerName) {
            dispatch(uploadStickerAction(selectedPackId, file, stickerName) as any);
        }
    }, [dispatch, file, selectedPackId, stickerName]);

    const handleCreatePack = useCallback(async () => {
        if (!newPackName.trim()) {
            return;
        }
        setCreatingPack(true);
        try {
            await dispatch(createPackAction(newPackName.trim(), false) as any);
            setNewPackName('');
            // Reload packs to get the new one
            await dispatch(loadPacks() as any);
        } finally {
            setCreatingPack(false);
        }
    }, [dispatch, newPackName]);

    const canUpload = file && selectedPackId && stickerName.trim();

    return (
        <div
            style={styles.overlay}
            onClick={(e) => {
                if (e.target === e.currentTarget) {
                    dispatch(hideUploadModal());
                }
            }}
        >
            <div style={styles.modal}>
                <div style={styles.title}>Upload Sticker</div>

                <div style={styles.field}>
                    <label style={styles.label}>Sticker Pack</label>
                    {packs.length > 0 ? (
                        <select
                            style={styles.select}
                            value={selectedPackId}
                            onChange={(e) => setSelectedPackId(e.target.value)}
                        >
                            {packs.map((pack: StickerPack) => (
                                <option key={pack.id} value={pack.id}>
                                    {pack.name}{pack.is_global ? ' (Global)' : ''}
                                </option>
                            ))}
                        </select>
                    ) : (
                        <div style={styles.hint}>No sticker packs yet. Create one below:</div>
                    )}
                    <div style={styles.newPackRow}>
                        <input
                            style={styles.newPackInput}
                            type="text"
                            value={newPackName}
                            onChange={(e) => setNewPackName(e.target.value)}
                            placeholder="New pack name..."
                            onKeyDown={(e) => {
                                if (e.key === 'Enter') {
                                    handleCreatePack();
                                }
                            }}
                        />
                        <button
                            style={{
                                ...styles.newPackBtn,
                                ...(creatingPack ? {opacity: 0.5} : {}),
                            }}
                            onClick={handleCreatePack}
                            disabled={creatingPack || !newPackName.trim()}
                        >
                            {creatingPack ? '...' : '+ Create'}
                        </button>
                    </div>
                </div>

                <div style={styles.field}>
                    <label style={styles.label}>Sticker Name</label>
                    <input
                        style={styles.input}
                        type="text"
                        value={stickerName}
                        onChange={(e) => setStickerName(e.target.value)}
                        placeholder="Enter sticker name"
                    />
                </div>

                <div style={styles.field}>
                    <label style={styles.label}>Image File</label>
                    <div
                        style={{
                            ...styles.dropZone,
                            ...(dragging ? styles.dropZoneActive : {}),
                        }}
                        onClick={() => fileInputRef.current?.click()}
                        onDragOver={(e) => {
                            e.preventDefault();
                            setDragging(true);
                        }}
                        onDragLeave={() => setDragging(false)}
                        onDrop={handleDrop}
                    >
                        {file ? file.name : 'Click or drag a file here'}
                        {previewUrl && (
                            <img src={previewUrl} alt="Preview" style={styles.preview} />
                        )}
                    </div>
                    <input
                        ref={fileInputRef}
                        type="file"
                        accept=".png,.gif,.webp,.jpg,.jpeg"
                        style={{display: 'none'}}
                        onChange={(e) => {
                            const selected = e.target.files?.[0];
                            if (selected) {
                                handleFileSelect(selected);
                            }
                        }}
                    />
                </div>

                {error && <div style={styles.error}>{error}</div>}

                <div style={styles.actions}>
                    <button
                        style={styles.cancelBtn}
                        onClick={() => dispatch(hideUploadModal())}
                    >
                        Cancel
                    </button>
                    <button
                        style={{
                            ...styles.uploadBtn,
                            ...(!canUpload ? styles.uploadBtnDisabled : {}),
                        }}
                        onClick={handleUpload}
                        disabled={!canUpload}
                    >
                        Upload
                    </button>
                </div>
            </div>
        </div>
    );
};

export default StickerUploadModal;
