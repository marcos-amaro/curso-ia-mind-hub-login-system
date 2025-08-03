# Instrucciones de Ejecución - Sistema de Login

## 🚀 Inicio Rápido

### 1. Backend (Go)

```bash
# Navegar al directorio del backend
cd backend

# Instalar dependencias
go mod tidy

# Ejecutar tests
go test -v

# Iniciar el servidor
go run .
```

El servidor estará disponible en: `http://localhost:8080`

### 2. Frontend (Svelte)

```bash
# Navegar al directorio del frontend
cd frontend

# Instalar dependencias
npm install

# Iniciar servidor de desarrollo
npm run dev
```

La aplicación estará disponible en: `http://localhost:5173`

## 📋 Pruebas del Sistema

### 1. Registro de Usuario
1. Abrir `http://localhost:5173`
2. Serás redirigido a `/login`
3. Hacer clic en "¿No tienes cuenta? Regístrate"
4. Completar el formulario de registro:
   - Username: `testuser`
   - Email: `test@example.com`
   - Password: `password123`
   - Confirmar Password: `password123`
5. Hacer clic en "Registrarse"

### 2. Login
1. Después del registro exitoso, ir a `/login`
2. Ingresar credenciales:
   - Usuario o Email: `testuser` (o `test@example.com`)
   - Password: `password123`
3. Hacer clic en "Iniciar Sesión"
4. Serás redirigido al dashboard

### 3. Dashboard
- Verás el panel de control con tu nombre de usuario
- Opción para cerrar sesión
- Diseño responsivo

## 🧪 Tests

### Backend Tests
```bash
cd backend
go test -v
```

Tests incluidos:
- ✅ Registro exitoso
- ✅ Validación de contraseñas que no coinciden
- ✅ Validación de contraseña corta
- ✅ Validación de usuario duplicado
- ✅ Login exitoso con username
- ✅ Login exitoso con email
- ✅ Credenciales inválidas
- ✅ JSON inválido

## 🔧 Configuración

### Variables de Entorno
- **Backend**: Puerto 8080 (configurable en `main.go`)
- **Frontend**: Puerto 5173 (configurable en `vite.config.ts`)
- **Base de datos**: SQLite en `./users.db`

### CORS
El backend está configurado para aceptar peticiones desde cualquier origen en desarrollo.

## 🐛 Solución de Problemas

### Backend no inicia
- Verificar que Go esté instalado: `go version`
- Verificar dependencias: `go mod tidy`
- Verificar puerto 8080 disponible

### Frontend no inicia
- Verificar Node.js instalado: `node --version`
- Instalar dependencias: `npm install`
- Verificar puerto 5173 disponible

### Tests fallan
- Verificar CGO deshabilitado: `$env:CGO_ENABLED=0`
- Limpiar cache: `go clean -cache`

### Base de datos
- Se crea automáticamente en `./users.db`
- Para resetear: eliminar archivo `users.db`

## 📱 Responsividad

El frontend está optimizado para:
- 📱 Móviles (320px+)
- 📱 Tablets (768px+)
- 💻 Desktop (1024px+)

## 🔐 Seguridad

- Contraseñas hasheadas con bcrypt
- JWT tokens con expiración de 24 horas
- Validaciones del lado del servidor
- Mensajes de error seguros

## 📊 Endpoints API

### POST /api/register
```json
{
  "username": "testuser",
  "email": "test@example.com",
  "password": "password123",
  "confirm_password": "password123"
}
```

### POST /api/login
```json
{
  "username": "testuser",
  "password": "password123"
}
```

## 🎯 Características Implementadas

✅ **Backend**
- Servidor HTTP con Gin
- Base de datos SQLite
- Hash de contraseñas con bcrypt
- JWT tokens para autenticación
- Validaciones de entrada
- Mensajes de error en español
- Tests unitarios completos

✅ **Frontend**
- SvelteKit con TypeScript
- Diseño responsivo y moderno
- Validaciones del lado del cliente
- Store de autenticación
- Rutas protegidas
- UI/UX optimizada

✅ **Seguridad**
- Contraseñas hasheadas
- Tokens JWT seguros
- Validaciones robustas
- CORS configurado
- Mensajes de error seguros

✅ **Tests**
- Tests unitarios completos
- Cobertura de casos de éxito
- Cobertura de casos de error
- Tests de integración 