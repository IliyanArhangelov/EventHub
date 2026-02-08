import axios from 'axios';

const api = axios.create({
    baseURL: 'http://localhost:8080', // Адресът на твоя Go сървър
});

// Автоматично добавяне на Token към всяка заявка (ако го има)
api.interceptors.request.use((config) => {
    const token = localStorage.getItem('token');
    if (token) {
        config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
});

export default api;