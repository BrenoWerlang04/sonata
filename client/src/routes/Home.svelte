<script>
  import { link } from 'svelte-routing'
</script>

<div class="container">
  <div class="hero">
    <div class="floating-shapes">
      <div class="shape shape-1"></div>
      <div class="shape shape-2"></div>
      <div class="shape shape-3"></div>
    </div>

    <div class="content">
      <div class="logo-container">
        <svg class="logo-svg" viewBox="0 0 200 200" fill="none">
          <circle cx="100" cy="100" r="80" fill="url(#gradient1)" opacity="0.2"/>
          <circle cx="100" cy="100" r="60" fill="url(#gradient2)" opacity="0.3"/>
          <text x="100" y="120" text-anchor="middle" fill="currentColor" font-size="80" font-weight="bold">☁️</text>
          <defs>
            <linearGradient id="gradient1" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" style="stop-color:#667eea"/>
              <stop offset="100%" style="stop-color:#764ba2"/>
            </linearGradient>
            <linearGradient id="gradient2" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" style="stop-color:#f093fb"/>
              <stop offset="100%" style="stop-color:#4facfe"/>
            </linearGradient>
          </defs>
        </svg>
      </div>

      <h1 class="title">
        <span class="gradient-text">Nuvem de Palavras</span>
      </h1>

      <p class="subtitle">
        Crie sessões interativas e colaborativas de nuvem de palavras em tempo real.
        <br/>
        Perfeito para workshops, aulas e eventos!
      </p>

      <div class="features">
        <div class="feature">
          <span class="feature-icon">🚀</span>
          <span class="feature-text">Tempo Real</span>
        </div>
        <div class="feature">
          <span class="feature-icon">👥</span>
          <span class="feature-text">Multi-usuário</span>
        </div>
        <div class="feature">
          <span class="feature-icon">📊</span>
          <span class="feature-text">Relatórios</span>
        </div>
      </div>

      <div class="buttons">
        <a href="/create" use:link class="btn btn-primary">
          <span class="btn-icon">✨</span>
          Criar Sala
        </a>
        <a href="/join" use:link class="btn btn-secondary">
          <span class="btn-icon">🚪</span>
          Entrar em uma Sala
        </a>
      </div>

      <p class="tip">Nenhuma conta necessária • Gratuito • Ilimitado</p>
    </div>
  </div>
</div>

<style>
  .container {
    display: flex;
    justify-content: center;
    align-items: center;
    min-height: 100vh;
    padding: 20px;
    position: relative;
    overflow: hidden;
  }

  .hero {
    position: relative;
    width: 100%;
    max-width: 700px;
  }

  .floating-shapes {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
  }

  .shape {
    position: absolute;
    border-radius: 50%;
    opacity: 0.1;
    animation: float 20s infinite ease-in-out;
  }

  .shape-1 {
    width: 300px;
    height: 300px;
    background: var(--primary);
    top: -100px;
    right: -100px;
    animation-delay: 0s;
  }

  .shape-2 {
    width: 200px;
    height: 200px;
    background: var(--secondary);
    bottom: -50px;
    left: -50px;
    animation-delay: 3s;
  }

  .shape-3 {
    width: 150px;
    height: 150px;
    background: var(--accent);
    top: 50%;
    left: -75px;
    animation-delay: 6s;
  }

  @keyframes float {
    0%, 100% {
      transform: translate(0, 0) rotate(0deg);
    }
    25% {
      transform: translate(30px, -30px) rotate(90deg);
    }
    50% {
      transform: translate(-20px, 20px) rotate(180deg);
    }
    75% {
      transform: translate(40px, 10px) rotate(270deg);
    }
  }

  .content {
    background: var(--card-bg);
    border-radius: 32px;
    padding: 60px 50px;
    box-shadow: var(--shadow-xl);
    text-align: center;
    position: relative;
    z-index: 1;
    backdrop-filter: blur(20px);
    border: 1px solid var(--border-color);
  }

  .logo-container {
    margin-bottom: 30px;
    animation: bounce 2s infinite ease-in-out;
  }

  @keyframes bounce {
    0%, 100% {
      transform: translateY(0);
    }
    50% {
      transform: translateY(-10px);
    }
  }

  .logo-svg {
    width: 120px;
    height: 120px;
    color: var(--text-primary);
    filter: drop-shadow(0 4px 12px rgba(102, 126, 234, 0.3));
  }

  .title {
    margin-bottom: 20px;
    animation: fadeInUp 0.8s ease;
  }

  .gradient-text {
    font-size: 3em;
    font-weight: 800;
    background: linear-gradient(135deg, var(--primary) 0%, var(--secondary) 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
    display: inline-block;
  }

  .subtitle {
    color: var(--text-secondary);
    font-size: 1.15em;
    line-height: 1.6;
    margin-bottom: 40px;
    animation: fadeInUp 0.8s ease 0.2s backwards;
  }

  .features {
    display: flex;
    justify-content: center;
    gap: 30px;
    margin-bottom: 40px;
    flex-wrap: wrap;
    animation: fadeInUp 0.8s ease 0.4s backwards;
  }

  .feature {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 15px 20px;
    background: var(--bg-primary);
    border-radius: 16px;
    transition: transform 0.3s ease;
  }

  .feature:hover {
    transform: translateY(-5px);
  }

  .feature-icon {
    font-size: 2em;
  }

  .feature-text {
    font-size: 0.9em;
    font-weight: 600;
    color: var(--text-primary);
  }

  .buttons {
    display: flex;
    gap: 15px;
    margin-bottom: 30px;
    animation: fadeInUp 0.8s ease 0.6s backwards;
  }

  @keyframes fadeInUp {
    from {
      opacity: 0;
      transform: translateY(30px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }

  .btn {
    flex: 1;
    padding: 18px 35px;
    border: none;
    border-radius: 16px;
    font-size: 1.1em;
    font-weight: 700;
    cursor: pointer;
    text-decoration: none;
    transition: all 0.3s ease;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 10px;
    position: relative;
    overflow: hidden;
  }

  .btn::before {
    content: '';
    position: absolute;
    top: 50%;
    left: 50%;
    width: 0;
    height: 0;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.3);
    transform: translate(-50%, -50%);
    transition: width 0.6s, height 0.6s;
  }

  .btn:hover::before {
    width: 300px;
    height: 300px;
  }

  .btn-icon {
    font-size: 1.2em;
    position: relative;
    z-index: 1;
  }

  .btn:hover {
    transform: translateY(-3px);
    box-shadow: var(--shadow-lg);
  }

  .btn:active {
    transform: translateY(-1px);
  }

  .btn-primary {
    background: linear-gradient(135deg, var(--primary) 0%, var(--secondary) 100%);
    color: white;
  }

  .btn-secondary {
    background: var(--card-bg);
    color: var(--primary);
    border: 2px solid var(--primary);
  }

  .tip {
    color: var(--text-tertiary);
    font-size: 0.9em;
    animation: fadeInUp 0.8s ease 0.8s backwards;
  }

  @media (max-width: 600px) {
    .content {
      padding: 40px 30px;
    }

    .gradient-text {
      font-size: 2em;
    }

    .buttons {
      flex-direction: column;
    }

    .features {
      gap: 15px;
    }

    .feature {
      padding: 12px 15px;
    }
  }
</style>
