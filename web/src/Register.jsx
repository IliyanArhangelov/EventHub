import { useState } from 'react';
import api from './api';
import { useNavigate, Link } from 'react-router-dom';

function Register() {
    const [email, setEmail] = useState('');
    const [password, setPassword] = useState('');
    const [role, setRole] = useState('user');
    const navigate = useNavigate();

    const handleRegister = async (e) => {
        e.preventDefault();
        try {
            await api.post('/register', { email, password, role });
            alert("Успешна регистрация!");
            navigate('/login');
        } catch (error) {
            alert("Грешка при регистрация!");
        }
    };

    return (
        <div className="auth-container">
            <div className="auth-card">
                <h2 style={{ textAlign: 'center', marginBottom: '30px' }}>Създай профил</h2>
                <form onSubmit={handleRegister}>
                    <label>Имейл</label>
                    <input
                        type="email"
                        placeholder="email@example.com"
                        value={email}
                        onChange={e => setEmail(e.target.value)}
                        required
                    />
                    <label>Парола</label>
                    <input
                        type="password"
                        placeholder="••••••••"
                        value={password}
                        onChange={e => setPassword(e.target.value)}
                        required
                    />
                    <label>Роля</label>
                    <select value={role} onChange={e => setRole(e.target.value)}>
                        <option value="user">Потребител</option>
                        <option value="organizer">Организатор</option>
                        <option value="admin">Администратор</option>
                    </select>
                    <button type="submit" className="primary-btn">РЕГИСТРАЦИЯ</button>
                </form>
                <p style={{ textAlign: 'center', marginTop: '20px', color: '#aaa' }}>
                    Вече имате профил? <Link to="/login" style={{ color: '#2563eb' }}>Влезте тук</Link>
                </p>
            </div>
        </div>
    );
}

export default Register;