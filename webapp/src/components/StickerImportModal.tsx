import React, {useState, useCallback, useRef} from 'react';
import {useDispatch} from 'react-redux';
import {importPackAction, hideImportModal} from '../actions';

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
        width: 420,
        backgroundColor: '#fff',
        borderRadius: 8,
        boxShadow: '0 8px 32px rgba(0, 0, 0, 0.2)',
        overflow: 'hidden',
    },
    header: {
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        padding: '12px 16px',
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
        padding: 16,
    },
    dropZone: {
        border: '2px dashed #ccc',
        borderRadius: 8,
        padding: 32,
        textAlign: 'center' as const,
        cursor: 'pointer',
        transition: 'border-color 0.2s, background-color 0.2s',
    },
    dropZoneActive: {
        borderColor: '#166de0',
        backgroundColor: '#f0f7ff',
    },
    dropZoneText: {
        fontSize: 13,
        color: '#666',
        margin: 0,
    },
    fileName: {
        fontSize: 13,
        color: '#333',
        fontWeight: 500,
        marginTop: 8,
    },
    options: {
        marginTop: 12,
        display: 'flex',
        alignItems: 'center',
        gap: 8,
    },
    checkbox: {
        cursor: 'pointer',
    },
    label: {
        fontSize: 13,
        color: '#333',
        cursor: 'pointer',
    },
    footer: {
        padding: '12px 16px',
        borderTop: '1px solid #e0e0e0',
        display: 'flex',
        justifyContent: 'flex-end',
        gap: 8,
    },
    cancelBtn: {
        padding: '6px 16px',
        fontSize: 13,
        backgroundColor: '#fff',
        color: '#333',
        border: '1px solid #ccc',
        borderRadius: 4,
        cursor: 'pointer',
    },
    importBtn: {
        padding: '6px 16px',
        fontSize: 13,
        backgroundColor: '#166de0',
        color: '#fff',
        border: 'none',
        borderRadius: 4,
        cursor: 'pointer',
    },
    importBtnDisabled: {
        padding: '6px 16px',
        fontSize: 13,
        backgroundColor: '#a0c4f1',
        color: '#fff',
        border: 'none',
        borderRadius: 4,
        cursor: 'not-allowed',
    },
    loading: {
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        padding: 24,
        fontSize: 13,
        color: '#666',
    },
    error: {
        fontSize: 12,
        color: '#d32f2f',
        marginTop: 8,
    },
};

const StickerImportModal: React.FC = () => {
    const dispatch = useDispatch();
    const fileInputRef = useRef<HTMLInputElement>(null);
    const [file, setFile] = useState<File | null>(null);
    const [isGlobal, setIsGlobal] = useState(false);
    const [importing, setImporting] = useState(false);
    const [dragOver, setDragOver] = useState(false);
    const [error, setError] = useState<string | null>(null);

    const handleClose = useCallback(() => {
        if (!importing) {
            dispatch(hideImportModal());
        }
    }, [dispatch, importing]);

    const handleOverlayClick = useCallback((e: React.MouseEvent) => {
        if (e.target === e.currentTarget) {
            handleClose();
        }
    }, [handleClose]);

    const handleFileSelect = useCallback((selectedFile: File) => {
        if (!selectedFile.name.toLowerCase().endsWith('.zip')) {
            setError('Please select a .zip file');
            return;
        }
        setFile(selectedFile);
        setError(null);
    }, []);

    const handleDrop = useCallback((e: React.DragEvent) => {
        e.preventDefault();
        setDragOver(false);
        const droppedFile = e.dataTransfer.files[0];
        if (droppedFile) {
            handleFileSelect(droppedFile);
        }
    }, [handleFileSelect]);

    const handleDragOver = useCallback((e: React.DragEvent) => {
        e.preventDefault();
        setDragOver(true);
    }, []);

    const handleDragLeave = useCallback(() => {
        setDragOver(false);
    }, []);

    const handleInputChange = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
        const selectedFile = e.target.files?.[0];
        if (selectedFile) {
            handleFileSelect(selectedFile);
        }
    }, [handleFileSelect]);

    const handleImport = useCallback(async () => {
        if (!file || importing) return;
        setImporting(true);
        setError(null);
        try {
            await (dispatch as any)(importPackAction(file, isGlobal));
        } catch (err: any) {
            setError(err.message || 'Import failed');
        } finally {
            setImporting(false);
        }
    }, [dispatch, file, isGlobal, importing]);

    return (
        <div style={styles.overlay} onClick={handleOverlayClick}>
            <div style={styles.modal} onClick={(e) => e.stopPropagation()}>
                <div style={styles.header}>
                    <span style={styles.title}>Import Sticker Pack</span>
                    <button style={styles.closeBtn} onClick={handleClose} title="Close">
                        &times;
                    </button>
                </div>
                <div style={styles.body}>
                    {importing ? (
                        <div style={styles.loading}>
                            Importing stickers...
                        </div>
                    ) : (
                        <>
                            <div
                                style={{
                                    ...styles.dropZone,
                                    ...(dragOver ? styles.dropZoneActive : {}),
                                }}
                                onClick={() => fileInputRef.current?.click()}
                                onDrop={handleDrop}
                                onDragOver={handleDragOver}
                                onDragLeave={handleDragLeave}
                            >
                                <p style={styles.dropZoneText}>
                                    Drop sticker pack .zip here or click to select
                                </p>
                                {file && (
                                    <p style={styles.fileName}>{file.name}</p>
                                )}
                            </div>
                            <input
                                ref={fileInputRef}
                                type="file"
                                accept=".zip"
                                style={{display: 'none'}}
                                onChange={handleInputChange}
                            />
                            <div style={styles.options}>
                                <input
                                    type="checkbox"
                                    id="import-global"
                                    checked={isGlobal}
                                    onChange={(e) => setIsGlobal(e.target.checked)}
                                    style={styles.checkbox}
                                />
                                <label htmlFor="import-global" style={styles.label}>
                                    Global pack (visible to all users)
                                </label>
                            </div>
                            {error && <p style={styles.error}>{error}</p>}
                        </>
                    )}
                </div>
                <div style={styles.footer}>
                    <button style={styles.cancelBtn} onClick={handleClose} disabled={importing}>
                        Cancel
                    </button>
                    <button
                        style={!file || importing ? styles.importBtnDisabled : styles.importBtn}
                        onClick={handleImport}
                        disabled={!file || importing}
                    >
                        {importing ? 'Importing...' : 'Import'}
                    </button>
                </div>
            </div>
        </div>
    );
};

export default StickerImportModal;
