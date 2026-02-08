import { useState } from 'react';
import api from './api'; // Използваме нашата конфигурация на axios
import { useNavigate } from 'react-router-dom';

function Register() {
    const [email, setEmail] = useState('');
    const [password, setPassword] = useState('');
    const [role, setRole] = useState('user'); // По подразбиране е 'user'
    const navigate = useNavigate();

    const handleRegister = async (e) => {
        e.preventDefault();
        try {
            // Изпращаме заявка към Go backend-a: POST /register
            await api.post('/register', {
                email,
                password,
                role
            });

            alert("Registration successful! Please log in.");
            navigate('/login'); // Препращаме към Login страницата
        } catch (error) {
            console.error(error);
            alert("Registration failed! Email might be taken.");
        }
    };

    return (
        <div style={{ padding: 20, maxWidth: 400, margin: '0 auto' }}>
            <h2>Create Account</h2>
            <form onSubmit={handleRegister} style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>

                <input
                    type="email"
                    placeholder="Email"
                    value={email}
                    onChange={e => setEmail(e.target.value)}
                    required
                    style={{ padding: 8 }}
                />

                <input
                    type="password"
                    placeholder="Password"
                    value={password}
                    onChange={e => setPassword(e.target.value)}
                    required
                    style={{ padding: 8 }}
                />

                {/* Избор на Роля */}
                <label>
                    Register as:
                    <select
                        value={role}
                        onChange={e => setRole(e.target.value)}
                        style={{ marginLeft: 10, padding: 5 }}
                    >
                        <option value="user">Client (User)</option>
                        <option value="organizer">Organizer</option>
                        <option value="admin">Administrator</option>
                    </select>
                </label>

                <button type="submit" style={{ padding: 10, cursor: 'pointer' }}>
                    Register
                </button>
            </form>

            <p style={{ marginTop: 20 }}>
                Already have an account? <a href="/login">Log in here</a>
            </p>
        </div>
    );
}

export default Register;