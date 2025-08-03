# Sistema de Login - Svelte + Go + SQLite

Un sistema completo de autenticación con frontend en Svelte, backend en Go y base de datos SQLite.

## 🚀 Características

### Backend (Go)
- **Framework**: Gin para el servidor HTTP
- **Base de datos**: SQLite con driver nativo
- **Autenticación**: JWT tokens
- **Seguridad**: Hash de contraseñas con bcrypt
- **Endpoints**:
  - `POST /api/register` - Registro de usuarios
  - `POST /api/login` - Inicio de sesión
- **Validaciones**: Campos obligatorios, formato de email, longitud de contraseña
- **Mensajes de error**: Respuestas amigables en español

### Frontend (Svelte)
- **Framework**: SvelteKit
- **Diseño**: Responsivo y moderno
- **Validaciones**: Del lado del cliente
- **Estado**: Store de autenticación
- **Rutas**:
  - `/` - Redirección automática
  - `/register` - Formulario de registro
  - `/login` - Formulario de login
  - `/dashboard` - Panel de control

## 📸 Capturas de Pantalla

### Formulario de Login
![Formulario de Login](screenshots/login-form.png)
*Formulario de inicio de sesión con validación de credenciales inválidas*

### Panel de Control
![Panel de Control](screenshots/dashboard.png)
*Panel de control mock que muestra el nombre de usuario y opciones de navegación*

### Formulario de Registro - Error de Usuario Duplicado
![Registro - Usuario Duplicado](screenshots/register-username-error.png)
*Formulario de registro mostrando error cuando el nombre de usuario ya existe*

### Formulario de Registro - Error de Email Duplicado
![Registro - Email Duplicado](screenshots/register-email-error.png)
*Formulario de registro mostrando error cuando el email ya está registrado*

## 📁 Estructura del Proyecto

```
login-system/
├── backend/
│   ├── main.go          # Servidor principal
│   ├── models.go        # Modelos de datos
│   ├── database.go      # Configuración de BD
│   ├── auth.go          # Funciones de autenticación
│   ├── handlers.go      # Handlers de endpoints
│   ├── main_test.go     # Tests unitarios
│   └── go.mod           # Dependencias
└── frontend/
    ├── src/
    │   ├── lib/
    │   │   ├── api.ts           # Servicio de API
    │   │   ├── stores.ts        # Store de autenticación
    │   │   └── components/
    │   │       ├── RegisterForm.svelte
    │   │       ├── LoginForm.svelte
    │   │       └── Dashboard.svelte
    │   └── routes/
    │       ├── +page.svelte     # Página principal
    │       ├── register/
    │       ├── login/
    │       └── dashboard/
    └── package.json
```

## 🛠️ Instalación y Configuración

### Prerrequisitos
- Go 1.21 o superior
- Node.js 18 o superior
- npm o yarn

### Backend

1. Navegar al directorio del backend:
```bash
cd backend
```

2. Instalar dependencias:
```bash
go mod tidy
```

3. Ejecutar tests:
```bash
go test -v
```

4. Iniciar el servidor:
```bash
go run .
```

El servidor estará disponible en `http://localhost:8080`

### Frontend

1. Navegar al directorio del frontend:
```bash
cd frontend
```

2. Instalar dependencias:
```bash
npm install
```

3. Iniciar el servidor de desarrollo:
```bash
npm run dev
```

La aplicación estará disponible en `http://localhost:5173`

## 🧪 Tests

### Tests del Backend

Los tests cubren los siguientes escenarios:

**Registro:**
- ✅ Registro exitoso
- ❌ Contraseñas que no coinciden
- ❌ Contraseña muy corta
- ❌ Usuario duplicado
- ❌ Email duplicado
- ❌ JSON inválido

**Login:**
- ✅ Login exitoso con username
- ✅ Login exitoso con email
- ❌ Credenciales inválidas
- ❌ Usuario inexistente

Para ejecutar los tests:
```bash
cd backend
go test -v
```

## 🔐 Seguridad

### Backend
- **Hash de contraseñas**: bcrypt con costo por defecto
- **JWT tokens**: Firmados con clave secreta
- **Validación de entrada**: Validación de campos y formato
- **CORS**: Configurado para desarrollo
- **Mensajes de error**: No revelan información sensible

### Frontend
- **Validaciones**: Del lado del cliente
- **Almacenamiento seguro**: localStorage para tokens
- **Protección de rutas**: Redirección automática
- **UI/UX**: Feedback visual para errores y éxito

## 📱 Responsividad

El frontend está completamente optimizado para dispositivos móviles:
- Diseño adaptativo
- Formularios optimizados para touch
- Tipografía escalable
- Espaciado responsivo

## 🎨 Diseño

- **Paleta de colores**: Gradientes modernos
- **Tipografía**: Sistema de fuentes escalable
- **Componentes**: Reutilizables y modulares
- **Animaciones**: Transiciones suaves
- **Iconografía**: Emojis para simplicidad

## 🔄 Flujo de Usuario

1. **Registro**:
   - Usuario accede a `/register`
   - Completa formulario con validaciones
   - Sistema crea cuenta y muestra mensaje de éxito
   - Usuario puede ir a login

2. **Login**:
   - Usuario accede a `/login`
   - Ingresa credenciales (username o email)
   - Sistema valida y genera token JWT
   - Redirección automática al dashboard

3. **Dashboard**:
   - Panel de control mock
   - Muestra nombre de usuario
   - Opción de cerrar sesión
   - Diseño responsivo

## 🚀 Despliegue

### Backend
```bash
cd backend
go build -o login-server
./login-server
```

### Frontend
```bash
cd frontend
npm run build
npm run preview
```

## 📝 Notas de Desarrollo

- **Base de datos**: Se crea automáticamente en `./users.db`
- **Tokens**: Expiran en 24 horas
- **CORS**: Configurado para desarrollo local
- **Logs**: Información de inicio y errores
- **Tests**: Base de datos de prueba separada

## 🤝 Contribución

1. Fork el proyecto
2. Crea una rama para tu feature
3. Commit tus cambios
4. Push a la rama
5. Abre un Pull Request

## 📄 Licencia

Este proyecto está bajo la Licencia MIT. 