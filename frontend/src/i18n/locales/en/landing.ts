export default {
  batchImageGuide: {
    title: 'Batch Image Generation',
    description: 'Submit multiple prompts in one job and download the generated images when complete'
  },
  // Home Page
  home: {
    viewOnGithub: 'View on GitHub',
    viewDocs: 'View Documentation',
    docs: 'Docs',
    switchToLight: 'Switch to Light Mode',
    switchToDark: 'Switch to Dark Mode',
    dashboard: 'Dashboard',
    login: 'Login',
    getStarted: 'Get Started',
    goToDashboard: 'Go to Dashboard',
    // User-focused value proposition
    heroSubtitle: 'One Key, All AI Models',
    heroDescription: 'No need to manage multiple subscriptions. Access Claude, GPT, Gemini and more with a single API key',
    tags: {
      subscriptionToApi: 'Subscription to API',
      stickySession: 'Session Persistence',
      realtimeBilling: 'Pay As You Go'
    },
    // Pain points section
    painPoints: {
      title: 'Sound Familiar?',
      items: {
        expensive: {
          title: 'High Subscription Costs',
          desc: 'Paying for multiple AI subscriptions that add up every month'
        },
        complex: {
          title: 'Account Chaos',
          desc: 'Managing scattered accounts and API keys across different platforms'
        },
        unstable: {
          title: 'Service Interruptions',
          desc: 'Single accounts hitting rate limits and disrupting your workflow'
        },
        noControl: {
          title: 'No Usage Control',
          desc: "Can't track where your money goes or limit team member usage"
        }
      }
    },
    // Solutions section
    solutions: {
      title: 'We Solve These Problems',
      subtitle: 'Three simple steps to stress-free AI access'
    },
    features: {
      unifiedGateway: 'One-Click Access',
      unifiedGatewayDesc: 'Get a single API key to call all connected AI models. No separate applications needed.',
      multiAccount: 'Always Reliable',
      multiAccountDesc: 'Smart routing across multiple upstream accounts with automatic failover. Say goodbye to errors.',
      balanceQuota: 'Pay What You Use',
      balanceQuotaDesc: 'Usage-based billing with quota limits. Full visibility into team consumption.'
    },
    // Comparison section
    comparison: {
      title: 'Why Choose Us?',
      headers: {
        feature: 'Comparison',
        official: 'Official Subscriptions',
        us: 'Our Platform'
      },
      items: {
        pricing: {
          feature: 'Pricing',
          official: 'Fixed monthly fee, pay even if unused',
          us: 'Pay only for what you use'
        },
        models: {
          feature: 'Model Selection',
          official: 'Single provider only',
          us: 'Switch between models freely'
        },
        management: {
          feature: 'Account Management',
          official: 'Manage each service separately',
          us: 'Unified key, one dashboard'
        },
        stability: {
          feature: 'Stability',
          official: 'Single account rate limits',
          us: 'Multi-account pool, auto-failover'
        },
        control: {
          feature: 'Usage Control',
          official: 'Not available',
          us: 'Quotas & detailed analytics'
        }
      }
    },
    providers: {
      title: 'Supported AI Models',
      description: 'One API, Multiple Choices',
      supported: 'Supported',
      soon: 'Soon',
      claude: 'Claude',
      gemini: 'Gemini',
      antigravity: 'Antigravity',
      more: 'More'
    },
    // CTA section
    cta: {
      title: 'Ready to Get Started?',
      description: 'Sign up now and get free trial credits to experience seamless AI access',
      button: 'Sign Up Free'
    },
    footer: {
      allRightsReserved: 'All rights reserved.',
      tagline: 'A unified, reliable, and transparent AI API gateway.',
      contact: 'Contact',
      productHeading: 'Product',
      accessHeading: 'Access & Support'
    },
    nav: {
      primaryLabel: 'Primary navigation',
      menu: 'Menu',
      home: 'Home',
      status: 'Status',
      keyUsage: 'Key Usage',
      register: 'Sign Up'
    },
    hero: {
      kicker: 'Unified AI API Gateway',
      headlinePrefix: 'One key for ',
      headlineAccent: 'every frontier model',
      browseModels: 'Explore Models',
      endpointLabel: 'API Base URL',
      copyEndpoint: 'Copy API base URL',
      keyOnlyHint: 'Only have an API key?',
      keyOnlyLink: 'Check usage without signing in'
    },
    showcase: {
      routingLabel: 'Gateway routing map',
      activeBadge: 'Live map',
      clientsLabel: 'Clients',
      providersLabel: 'Providers',
      pauseStrip: 'Pause provider strip',
      playStrip: 'Play provider strip'
    },
    metrics: {
      platforms: 'Supported platforms',
      models: 'Public models',
      liveSync: 'Live sync',
      protocols: 'Native protocols',
      baseline: 'Default baseline rate'
    },
    code: {
      tablistLabel: 'Choose a client quick-start example',
      copy: 'Copy',
      copied: 'Copied',
      statusReady: 'Streaming and standard SDKs supported',
      envNote: 'Replace sk-your-api-key with your actual key.'
    },
    plazaPreview: {
      kicker: 'Model Plaza',
      title: 'Browse live available models by platform',
      description: 'Synced directly from active public groups and reference pricing. Sign in to view exclusive groups and personal rates.',
      tablistLabel: 'Filter model preview by platform',
      allPlatforms: 'All',
      viewAll: 'View all {count} models and full pricing',
      viewFull: 'Open Model Plaza',
      loading: 'Loading model catalog…',
      loadFailed: 'Could not load the preview right now. You can still open the full Model Plaza.',
      empty: 'No public model groups are listed right now. Sign in to see your exclusive groups.',
      lockedTitle: 'Sign in to inspect models and pricing',
      lockedDesc: 'This site requires authentication to browse the Model Plaza. Sign in to view available groups, models, and personal multipliers.',
      lockedCta: 'Sign In',
      perMillionShort: '/ 1M',
      officialShort: 'Official',
      moreTiers: 'Tiered',
      platformModels: '{count} models',
      providerStripLabel: 'Supported model platforms'
    },
    bento: {
      kicker: 'Capabilities',
      title: 'One endpoint built for everyday work',
      description: 'Consolidate provider keys, account pooling, cache-friendly routing, and usage accounting behind a single gateway.',
      dualAccount: 'Console account',
      dualKey: 'Standalone API key',
      items: {
        protocol: {
          title: 'Multi-protocol compatibility',
          desc: 'Speaks OpenAI Chat/Responses, Anthropic Messages, and native Gemini APIs—point your existing SDKs to one base URL.'
        },
        routing: {
          title: 'Account pooling & failover',
          desc: 'Balances requests across upstream accounts and shifts away from rate-limited or unhealthy backends automatically.'
        },
        cache: {
          title: 'Sticky sessions & prompt caching',
          desc: 'Keeps active sessions on consistent upstream routing to improve prompt cache hit rates on long threads and coding sessions.'
        },
        billing: {
          title: 'Transparent usage accounting',
          desc: 'Tracks exact token consumption and group multipliers, with per-key quota limits and daily usage breakdowns.'
        },
        clients: {
          title: 'Ready for popular tools',
          desc: 'Works smoothly with Claude Code, Codex, Gemini CLI, Cursor, Cherry Studio, and official SDKs.'
        },
        dualAccess: {
          title: 'Account or API-key access',
          desc: 'Full accounts can manage keys inside the console; users given a single API key can call endpoints and check usage directly.'
        }
      }
    },
    tools: {
      kicker: 'Status & Self-Service',
      title: 'Check channel health and remaining quota anytime',
      statusTitle: 'Channel Status Monitor',
      statusDescAnon: 'Inspect upstream channel availability and health checks. Sign in after clicking to view live monitor panels.',
      statusDescAuth: 'Monitor upstream channel availability, recent health checks, and response status in real time.',
      statusCta: 'Open Status Monitor',
      statusAuthBadge: 'Sign-in',
      keyTitle: 'API Key Usage Lookup',
      keyDesc: 'Paste any sk- key to inspect remaining quota, window limits, and daily spending without a console account.',
      keyCta: 'Check Key Usage'
    },
    pricing: {
      kicker: 'Pricing & Multipliers',
      title: 'Clear billing with a 1× baseline by default',
      description: 'When no custom discount or time rule is configured, requests are settled at the model base price multiplied by 1×.',
      formulaLabel: 'Standard formula',
      formulaResult: 'Effective cost',
      formulaBase: 'Model base price',
      formulaRate: 'Effective rate',
      defaultBadge: 'Default 1× baseline',
      groupsTitle: 'Public group multipliers',
      groupsEmpty: 'Once public groups are enabled, their effective multipliers and model counts appear here automatically.',
      notesTitle: 'Site notes',
      viewPlaza: 'View full model pricing table',
      cards: {
        base: {
          title: 'Aligned with official token pricing',
          desc: 'Chat models meter input and output separately per 1M tokens. See the Model Plaza for exact per-model reference figures.'
        },
        group: {
          title: 'Group & personal multipliers',
          desc: 'Groups default to 1×. If an administrator assigns you a personal multiplier, it overrides the group default.'
        },
        cache: {
          title: 'Lower cost on cache reads',
          desc: 'Requests hitting prompt cache are billed at the reduced cache-read rate, saving quota on iterative coding and long context.'
        },
        dynamic: {
          title: 'Peak & tiered rules clearly labeled',
          desc: 'When a group enables peak-hour multipliers or long-context tiers, they are highlighted directly on the Model Plaza.'
        }
      }
    },
    steps: {
      kicker: 'Quick Start',
      title: 'Up and running in three steps',
      description: 'Minimal setup so you can start calling models from your terminal or editor right away.',
      items: {
        obtain: {
          title: 'Get an account or API key',
          desc: 'Sign in with an account issued by the administrator to create keys, or use the sk- API key shared with you directly.'
        },
        configure: {
          title: 'Set the base URL and model ID',
          desc: 'Point your client to this site’s API base URL and copy the exact model ID from the Model Plaza.'
        },
        monitor: {
          title: 'Track usage and status',
          desc: 'Review spending in the console or the Key Usage page, and check the status monitor whenever you want to verify channel health.'
        }
      }
    },
    faq: {
      kicker: 'FAQ',
      title: 'Common questions before you start',
      description: 'Default guidance covering both console accounts and standalone API keys.',
      items: {
        q1: 'How do I get an account or API key?',
        a1: 'This gateway is primarily shared by invitation. Ask the site administrator for a console account or a ready-to-use API key. If public registration is enabled, you can also sign up from the top bar.',
        q2: 'I only have an API key and no account—how do I check my balance?',
        a2: 'Open Key Usage (/key-usage) from the navigation bar and paste your API key to view remaining quota, window limits, and daily usage without signing in.',
        q3: 'How are prices and multipliers calculated?',
        a3: 'Effective cost equals model base price multiplied by the effective rate. With default settings the multiplier is 1×; group discounts or personal multipliers apply automatically when configured.',
        q4: 'Which coding tools and clients are supported?',
        a4: 'Any client that supports a custom base URL works, including Claude Code, Codex, Gemini CLI, Cursor, Cline, Cherry Studio, and the official OpenAI and Anthropic SDKs.',
        q5: 'Why is a model or my personal multiplier missing in the Model Plaza?',
        a5: 'Anonymous visitors only see active public groups and their enabled models. Sign in to view exclusive groups assigned to your account and your personal multiplier.',
        q6: 'What should I check if a request fails or feels slow?',
        a6: 'Double-check your base URL, API key, and exact model ID copied from the Model Plaza. If everything matches, open the status monitor after signing in or reach out to the administrator.'
      }
    },
    ctaBanner: {
      title: 'Ready to connect',
      descAuth: 'You are signed in—head to your console to manage keys or explore available models in the Model Plaza.',
      descInvite: 'Sign in if you have an account, or explore the Model Plaza and check API key usage directly.',
      descOpen: 'Create an account or sign in to create your API key and connect your preferred client.',
      primaryAuth: 'Open Console',
      primaryInvite: 'Sign In',
      primaryOpen: 'Create Account',
      secondaryPlaza: 'Explore Models',
      secondaryKey: 'Check Key Usage'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'API Key Usage',
    subtitle: 'Enter your API Key to view real-time spending and usage status',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: 'Query',
    querying: 'Querying...',
    privacyNote: 'Your Key is processed locally in the browser and will not be stored',
    dateRange: 'Date Range:',
    dateRangeToday: 'Today',
    dateRange7d: '7 Days',
    dateRange30d: '30 Days',
    dateRange90d: '90 Days',
    dateRangeCustom: 'Custom',
    apply: 'Apply',
    used: 'Used',
    detailInfo: 'Detail Information',
    tokenStats: 'Token Statistics',
    dailyDetail: 'Daily Detail',
    modelStats: 'Model Usage Statistics',
    // Table headers
    date: 'Date',
    model: 'Model',
    requests: 'Requests',
    inputTokens: 'Input Tokens',
    outputTokens: 'Output Tokens',
    cacheCreationTokens: 'Cache Creation',
    cacheReadTokens: 'Cache Read',
    cacheWriteTokens: 'Cache Write',
    totalTokens: 'Total Tokens',
    cost: 'Cost',
    // Status
    quotaMode: 'Key Quota Mode',
    walletBalance: 'Wallet Balance',
    // Ring card titles
    totalQuota: 'Cumulative Quota',
    limit5h: '5-Hour Limit',
    keyDailyQuota: 'Daily quota (resets at 00:00 Beijing time)',
    limitDaily: 'Daily Limit',
    limit7d: '7-Day Limit',
    limitWeekly: 'Weekly Limit',
    limitMonthly: 'Monthly Limit',
    // Detail rows
    remainingQuota: 'Remaining Quota',
    expiresAt: 'Expires At',
    todayExpires: '(expires today)',
    daysLeft: '({days} days)',
    usedQuota: 'Used Quota',
    resetNow: 'Resetting soon',
    subscriptionType: 'Subscription Type',
    billingType: 'Billing Type',
    subscriptionExpires: 'Subscription Expires',
    // Usage stat cells
    todayRequests: 'Today Requests',
    todayInputTokens: 'Today Input',
    todayOutputTokens: 'Today Output',
    todayTokens: 'Today Tokens',
    todayCacheCreation: 'Today Cache Creation',
    todayCacheRead: 'Today Cache Read',
    todayCost: 'Today Cost',
    rpmTpm: 'RPM / TPM',
    totalRequests: 'Total Requests',
    totalInputTokens: 'Total Input',
    totalOutputTokens: 'Total Output',
    totalTokensLabel: 'Total Tokens',
    totalCacheCreation: 'Total Cache Creation',
    totalCacheRead: 'Total Cache Read',
    totalCost: 'Total Cost',
    avgDuration: 'Avg Duration',
    // Messages
    enterApiKey: 'Please enter an API Key',
    querySuccess: 'Query successful',
    queryFailed: 'Query failed',
    queryFailedRetry: 'Query failed, please try again later',
    noDailyUsage: 'No daily usage data',
  },

  // Setup Wizard
  setup: {
    title: 'Sub2API Setup',
    description: 'Configure your Sub2API instance',
    database: {
      title: 'Database Configuration',
      description: 'Connect to your PostgreSQL database',
      host: 'Host',
      port: 'Port',
      username: 'Username',
      password: 'Password',
      databaseName: 'Database Name',
      sslMode: 'SSL Mode',
      passwordPlaceholder: 'Password',
      ssl: {
        disable: 'Disable',
        require: 'Require',
        verifyCa: 'Verify CA',
        verifyFull: 'Verify Full'
      }
    },
    redis: {
      title: 'Redis Configuration',
      description: 'Connect to your Redis server',
      host: 'Host',
      port: 'Port',
      username: 'Username (optional)',
      password: 'Password (optional)',
      database: 'Database',
      usernamePlaceholder: 'Leave empty for default user',
      passwordPlaceholder: 'Password',
      enableTls: 'Enable TLS',
      enableTlsHint: 'Use TLS when connecting to Redis (public CA certs)'
    },
    admin: {
      title: 'Admin Account',
      description: 'Create your administrator account',
      email: 'Email',
      password: 'Password',
      confirmPassword: 'Confirm Password',
      passwordPlaceholder: 'Min 8 characters',
      confirmPasswordPlaceholder: 'Confirm password',
      passwordMismatch: 'Passwords do not match'
    },
    ready: {
      title: 'Ready to Install',
      description: 'Review your configuration and complete setup',
      database: 'Database',
      redis: 'Redis',
      adminEmail: 'Admin Email'
    },
    status: {
      testing: 'Testing...',
      success: 'Connection Successful',
      testConnection: 'Test Connection',
      installing: 'Installing...',
      completeInstallation: 'Complete Installation',
      completed: 'Installation completed!',
      redirecting: 'Redirecting to login page...',
      restarting: 'Service is restarting, please wait...',
      timeout: 'Service restart is taking longer than expected. Please refresh the page manually.'
    }
  },

  // Common
}
