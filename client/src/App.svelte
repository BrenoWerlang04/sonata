<script>
  import { Router, Route } from 'svelte-routing'
  import { onMount } from 'svelte'
  import Home from './routes/Home.svelte'
  import CreateRoom from './routes/CreateRoom.svelte'
  import OwnerRoom from './routes/OwnerRoom.svelte'
  import JoinRoom from './routes/JoinRoom.svelte'
  import ParticipantRoom from './routes/ParticipantRoom.svelte'
  import Report from './routes/Report.svelte'
  import { theme } from './lib/themeStore.js'

  $: if (typeof document !== 'undefined') {
    document.documentElement.setAttribute('data-theme', $theme)
  }

  onMount(() => {
    document.documentElement.setAttribute('data-theme', $theme)
  })
</script>

<Router>
  <Route path="/" component={Home} />
  <Route path="/create" component={CreateRoom} />
  <Route path="/owner/:roomId/:ownerId" component={OwnerRoom} />
  <Route path="/join" component={JoinRoom} />
  <Route path="/participant/:roomId" component={ParticipantRoom} />
  <Route path="/report/:roomId" component={Report} />
</Router>

<style global>
  :root {
    --primary: #667eea;
    --primary-dark: #5568d3;
    --secondary: #764ba2;
    --accent: #f093fb;
    --success: #43e97b;
    --danger: #fa5252;
    --warning: #ffd93d;

    /* Light theme */
    --bg-primary: #f8f9fa;
    --bg-secondary: #ffffff;
    --bg-gradient: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    --card-bg: #ffffff;
    --text-primary: #1a1a1a;
    --text-secondary: #666666;
    --text-tertiary: #999999;
    --border-color: #e0e0e0;
    --shadow-sm: 0 2px 8px rgba(0, 0, 0, 0.08);
    --shadow-md: 0 4px 16px rgba(0, 0, 0, 0.12);
    --shadow-lg: 0 8px 32px rgba(0, 0, 0, 0.16);
    --shadow-xl: 0 16px 48px rgba(0, 0, 0, 0.2);
  }

  [data-theme="dark"] {
    --bg-primary: #0a0a0a;
    --bg-secondary: #1a1a1a;
    --bg-gradient: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
    --card-bg: #1e1e1e;
    --text-primary: #f8f9fa;
    --text-secondary: #b8b8b8;
    --text-tertiary: #888888;
    --border-color: #333333;
    --shadow-sm: 0 2px 8px rgba(0, 0, 0, 0.4);
    --shadow-md: 0 4px 16px rgba(0, 0, 0, 0.5);
    --shadow-lg: 0 8px 32px rgba(0, 0, 0, 0.6);
    --shadow-xl: 0 16px 48px rgba(0, 0, 0, 0.7);
  }

  * {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
  }

  body {
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, 'Helvetica Neue', sans-serif;
    background: var(--bg-gradient);
    min-height: 100vh;
    color: var(--text-primary);
    transition: background 0.3s ease, color 0.3s ease;
  }

  #app {
    min-height: 100vh;
  }

  ::selection {
    background: var(--primary);
    color: white;
  }

  ::-webkit-scrollbar {
    width: 10px;
    height: 10px;
  }

  ::-webkit-scrollbar-track {
    background: var(--bg-secondary);
  }

  ::-webkit-scrollbar-thumb {
    background: var(--border-color);
    border-radius: 5px;
  }

  ::-webkit-scrollbar-thumb:hover {
    background: var(--text-tertiary);
  }
</style>
