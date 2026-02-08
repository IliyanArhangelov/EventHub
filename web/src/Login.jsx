import { useState } from 'react';
import api from './api';
import { useNavigate } from 'react-router-dom';

function Login() {
    const [email, setEmail] = useState('');
    const [password, setPassword] = useState('');
    const navigate = useNavigate();

    const handleLogin = async (e) => {
        e.preventDefault();
        try {
            const response = await api.post('/login', { email, password });

            // 1. Запазваме токена И РОЛЯТА
            localStorage.setItem('token', response.data.token);
            localStorage.setItem('role', response.data.role); // <--- НОВО

            // 2. Пренасочваме
            navigate('/events');

        } catch (error) {
            console.error(error);
            alert("Грешен имейл или парола!");
        }
    };

    return (
        <div style={{ padding: 20, maxWidth: 400, margin: '0 auto' }}>
            <h2>Вход (Login)</h2>
            <form onSubmit={handleLogin} style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                <input
                    type="email" placeholder="Email"
                    value={email} onChange={e => setEmail(e.target.value)}
                    style={{ padding: 10 }}
                />
                <input
                    type="password" placeholder="Password"
                    value={password} onChange={e => setPassword(e.target.value)}
                    style={{ padding: 10 }}
                />
                <button type="submit" style={{ padding: 10, background: 'blue', color: 'white', border: 'none' }}>
                    Влез
                </button>
            </form>
        </div>
    );
}

export default Login;