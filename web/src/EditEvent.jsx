import { useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import api from './api';

function EditEvent() {
    const navigate = useNavigate();
    const location = useLocation();

    const eventData = location.state?.event;

    const formatDate = (dateStr) => {
        if (!dateStr) return '';
        try {
            return new Date(dateStr).toISOString().slice(0, 16);
        } catch (e) {
            return '';
        }
    };

    const [title, setTitle] = useState(eventData?.title || '');
    const [description, setDescription] = useState(eventData?.description || '');

    const [start, setStart] = useState(formatDate(eventData?.start_time));
    const [end, setEnd] = useState(formatDate(eventData?.end_time));

    const [imageUrl, setImageUrl] = useState(eventData?.image_url || '');

    const [locName, setLocName] = useState(eventData?.location?.name || '');
    const [locAddress, setLocAddress] = useState(eventData?.location?.address || '');
    const [locCapacity, setLocCapacity] = useState(eventData?.location?.capacity || 100);

    const [file, setFile] = useState(null);
    const [uploading, setUploading] = useState(false);

    if (!eventData) {
        return (
            <div style={{color: 'white', padding: 20, textAlign: 'center'}}>
                <h2>⚠️ Грешка</h2>
                <p>Няма избрано събитие за редакция.</p>
                <button
                    onClick={() => navigate('/my-created-events')}
                    style={{padding: 10, cursor: 'pointer'}}
                >
                    Назад към моите събития
                </button>
            </div>
        );
    }

    const handleSubmit = async (e) => {
        e.preventDefault();

        let finalImageUrl = imageUrl;
        if (file) {
            setUploading(true);
            const formData = new FormData();
            formData.append('file', file);

            try {
                const res = await api.post('/upload', formData, {
                    headers: { 'Content-Type': 'multipart/form-data' }
                });
                finalImageUrl = res.data.url;
            } catch (err) {
                alert("Грешка при качване на снимката");
                setUploading(false);
                return;
            }
        }

        const updateData = {
            id: eventData.id,
            title,
            description,
            image_url: finalImageUrl,
            start_time: new Date(start).toISOString(),
            end_time: new Date(end).toISOString(),
            location: {
                id: eventData.location.id,
                name: locName,
                address: locAddress,
                capacity: parseInt(locCapacity),
                coordinates: ""
            }
        };

        try {
            await api.put('/events', updateData);
            alert("✅ Събитието е обновено успешно!");
            navigate('/my-created-events');
        } catch (error) {
            console.error(error);
            alert("Грешка при запис на промените.");
        } finally {
            setUploading(false);
        }
    };

    const containerStyle = {
        maxWidth: '700px',
        margin: '40px auto',
        padding: '30px',
        backgroundColor: '#2a2a2a',
        borderRadius: '10px',
        boxShadow: '0 4px 15px rgba(0,0,0,0.5)',
        color: '#ffffff'
    };

    const inputStyle = {
        width: '100%',
        padding: '12px',
        marginBottom: '15px',
        backgroundColor: '#333',
        border: '1px solid #555',
        borderRadius: '6px',
        color: 'white',
        fontSize: '1rem',
        boxSizing: 'border-box'
    };

    return (
        <div style={containerStyle}>
            <h1 style={{textAlign: 'center', marginTop: 0}}>✏️ Редактиране</h1>

            <form onSubmit={handleSubmit}>
                <label style={{display: 'block', marginBottom: 5}}>Заглавие</label>
                <input style={inputStyle} type="text" value={title} onChange={e => setTitle(e.target.value)} required />

                <label style={{display: 'block', marginBottom: 5}}>Описание</label>
                <textarea
                    style={{...inputStyle, height: '100px', resize: 'vertical'}}
                    value={description} onChange={e => setDescription(e.target.value)}
                    required
                />

                <div style={{display: 'flex', gap: '20px'}}>
                    <div style={{flex: 1}}>
                        <label style={{display: 'block', marginBottom: 5}}>Начало</label>
                        <input style={inputStyle} type="datetime-local" value={start} onChange={e => setStart(e.target.value)} required />
                    </div>
                    <div style={{flex: 1}}>
                        <label style={{display: 'block', marginBottom: 5}}>Край</label>
                        <input style={inputStyle} type="datetime-local" value={end} onChange={e => setEnd(e.target.value)} required />
                    </div>
                </div>

                <label style={{display: 'block', marginBottom: 5}}>Смени снимка (опционално)</label>
                <input style={inputStyle} type="file" onChange={e => setFile(e.target.files[0])} />

                <h3 style={{borderBottom: '1px solid #444', paddingBottom: 10}}>📍 Локация</h3>

                <label style={{display: 'block', marginBottom: 5}}>Име на мястото</label>
                <input style={inputStyle} type="text" value={locName} onChange={e => setLocName(e.target.value)} required />

                <label style={{display: 'block', marginBottom: 5}}>Адрес</label>
                <input style={inputStyle} type="text" value={locAddress} onChange={e => setLocAddress(e.target.value)} required />

                <label style={{display: 'block', marginBottom: 5}}>Капацитет</label>
                <input style={inputStyle} type="number" value={locCapacity} onChange={e => setLocCapacity(e.target.value)} required />

                <button
                    type="submit"
                    disabled={uploading}
                    style={{
                        width: '100%',
                        padding: '15px',
                        backgroundColor: uploading ? '#555' : '#ffc107',
                        color: 'black',
                        fontSize: '18px',
                        fontWeight: 'bold',
                        border: 'none',
                        borderRadius: '8px',
                        cursor: uploading ? 'not-allowed' : 'pointer',
                        marginTop: '10px'
                    }}
                >
                    {uploading ? "ЗАПАЗВАНЕ..." : "💾 ЗАПАЗИ ПРОМЕНИТЕ"}
                </button>

                <button
                    type="button"
                    onClick={() => navigate('/my-created-events')}
                    style={{
                        width: '100%',
                        padding: '10px',
                        backgroundColor: 'transparent',
                        color: '#aaa',
                        border: 'none',
                        cursor: 'pointer',
                        marginTop: '10px'
                    }}
                >
                    Отказ
                </button>

            </form>
        </div>
    );
}

export default EditEvent;