export default {
  batchImageGuide: {
    title: '图片批量生成',
    description: '一次提交多条提示词，任务完成后可统一下载图片结果'
  },
  // Home Page
  home: {
    viewOnGithub: '在 GitHub 上查看',
    viewDocs: '查看文档',
    docs: '文档',
    switchToLight: '切换到浅色模式',
    switchToDark: '切换到深色模式',
    dashboard: '控制台',
    login: '登录',
    getStarted: '立即开始',
    goToDashboard: '进入控制台',
    // 新增：面向用户的价值主张
    heroSubtitle: '一个密钥，畅用多个 AI 模型',
    heroDescription: '无需管理多个订阅账号，一站式接入 Claude、GPT、Gemini 等主流 AI 服务',
    tags: {
      subscriptionToApi: '订阅转 API',
      stickySession: '会话保持',
      realtimeBilling: '按量计费'
    },
    // 用户痛点区块
    painPoints: {
      title: '你是否也遇到这些问题？',
      items: {
        expensive: {
          title: '订阅费用高',
          desc: '每个 AI 服务都要单独订阅，每月支出越来越多'
        },
        complex: {
          title: '多账号难管理',
          desc: '不同平台的账号、密钥分散各处，管理起来很麻烦'
        },
        unstable: {
          title: '服务不稳定',
          desc: '单一账号容易触发限制，影响正常使用'
        },
        noControl: {
          title: '用量无法控制',
          desc: '不知道钱花在哪了，也无法限制团队成员的使用'
        }
      }
    },
    // 解决方案区块
    solutions: {
      title: '我们帮你解决',
      subtitle: '简单三步，开始省心使用 AI'
    },
    features: {
      unifiedGateway: '一键接入',
      unifiedGatewayDesc: '获取一个 API 密钥，即可调用所有已接入的 AI 模型，无需分别申请。',
      multiAccount: '稳定可靠',
      multiAccountDesc: '智能调度多个上游账号，自动切换和负载均衡，告别频繁报错。',
      balanceQuota: '用多少付多少',
      balanceQuotaDesc: '按实际使用量计费，支持设置配额上限，团队用量一目了然。'
    },
    // 优势对比
    comparison: {
      title: '为什么选择我们？',
      headers: {
        feature: '对比项',
        official: '官方订阅',
        us: '本平台'
      },
      items: {
        pricing: {
          feature: '付费方式',
          official: '固定月费，用不完也付',
          us: '按量付费，用多少付多少'
        },
        models: {
          feature: '模型选择',
          official: '单一服务商',
          us: '多模型随意切换'
        },
        management: {
          feature: '账号管理',
          official: '每个服务单独管理',
          us: '统一密钥，一站管理'
        },
        stability: {
          feature: '服务稳定性',
          official: '单账号易触发限制',
          us: '多账号池，自动切换'
        },
        control: {
          feature: '用量控制',
          official: '无法限制',
          us: '可设配额、查明细'
        }
      }
    },
    providers: {
      title: '已支持的 AI 模型',
      description: '一个 API，多种选择',
      supported: '已支持',
      soon: '即将推出',
      claude: 'Claude',
      gemini: 'Gemini',
      antigravity: 'Antigravity',
      more: '更多'
    },
    // CTA 区块
    cta: {
      title: '准备好开始了吗？',
      description: '注册即可获得免费试用额度，体验一站式 AI 服务',
      button: '免费注册'
    },
    footer: {
      allRightsReserved: '保留所有权利。',
      tagline: '统一、稳定、透明的 AI API 网关。',
      contact: '联系管理员',
      productHeading: '产品入口',
      accessHeading: '接入与支持'
    },
    nav: {
      primaryLabel: '主导航',
      menu: '菜单',
      home: '首页',
      status: '状态监控',
      keyUsage: 'Key 查询',
      register: '注册'
    },
    hero: {
      kicker: '统一 AI 接口网关',
      headlinePrefix: '一个密钥，连接',
      headlineAccent: '主流 AI 模型',
      browseModels: '浏览模型广场',
      endpointLabel: 'API 接口地址',
      copyEndpoint: '复制接口地址',
      keyOnlyHint: '仅持有 API Key？',
      keyOnlyLink: '免登录查询用量'
    },
    showcase: {
      routingLabel: '统一路由拓扑',
      activeBadge: '实时映射',
      clientsLabel: '客户端',
      providersLabel: '上游平台',
      pauseStrip: '暂停平台滚动',
      playStrip: '恢复平台滚动'
    },
    metrics: {
      platforms: '支持模型平台',
      models: '公开可用模型',
      liveSync: '实时同步',
      protocols: '兼容原生协议',
      baseline: '默认基准倍率'
    },
    code: {
      tablistLabel: '选择客户端接入示例',
      copy: '复制',
      copied: '已复制',
      statusReady: '支持流式输出与标准 SDK',
      envNote: '将示例中的 sk-your-api-key 替换为你的实际密钥即可。'
    },
    plazaPreview: {
      kicker: '模型广场',
      title: '按平台浏览实时可用模型',
      description: '直接同步当前站点已启用的公开分组与参考价格；登录账号后还可查看专属分组与个人倍率。',
      tablistLabel: '按平台筛选模型预览',
      allPlatforms: '全部',
      viewAll: '查看全部 {count} 个模型与完整价目',
      viewFull: '打开完整模型广场',
      loading: '正在加载模型目录…',
      loadFailed: '暂时无法读取模型目录，你仍可直接打开完整模型广场重试。',
      empty: '当前暂无公开展示的模型分组，登录后可查看你的专属分组。',
      lockedTitle: '登录后查看可用模型与价目',
      lockedDesc: '当前站点已开启模型广场访问限制，使用你的账号登录后即可浏览可用分组、模型清单与专属倍率。',
      lockedCta: '立即登录',
      perMillionShort: '/ 1M',
      officialShort: '官方',
      moreTiers: '含阶梯价',
      platformModels: '{count} 个模型',
      providerStripLabel: '支持的模型平台'
    },
    bento: {
      kicker: '核心能力',
      title: '一套接口，覆盖日常开发与协作',
      description: '把多平台密钥、账号轮询、缓存复用与额度计量统一收口在一个稳定网关后方。',
      dualAccount: '控制台账号',
      dualKey: '独立 API Key',
      items: {
        protocol: {
          title: '统一多协议网关',
          desc: '兼容 OpenAI Chat/Responses、Anthropic Messages 与 Gemini 原生协议，现有代码与 SDK 改一下地址即可接入。'
        },
        routing: {
          title: '多账号池与智能调度',
          desc: '后端支持多上游账号负载均衡与异常自动切换，降低单一账号限流带来的中断。'
        },
        cache: {
          title: '会话粘性与缓存命中',
          desc: '同会话优先路由到稳定节点，提升长上下文与编码工具的提示词缓存复用率。'
        },
        billing: {
          title: '透明计量与按量计费',
          desc: '按实际请求 Token 与分组倍率精确扣费，支持单 Key 限额与按日消费明细追踪。'
        },
        clients: {
          title: '主流客户端开箱即用',
          desc: '原生适配 Claude Code、Codex、Gemini CLI、Cursor、Cherry Studio 等常见开发与对话工具。'
        },
        dualAccess: {
          title: '账号与 API Key 双模式',
          desc: '有账号可进控制台自主管理密钥与用量；仅拿到单个 API Key 也能直接调用并免登录查询额度。'
        }
      }
    },
    tools: {
      kicker: '运行状态与自助工具',
      title: '随时确认通道健康与剩余额度',
      statusTitle: '渠道状态监控',
      statusDescAnon: '查看各上游通道的可用性与健康探测记录，点击后登录后即可查看。',
      statusDescAuth: '实时查看各上游通道的可用性、历史状态与响应健康情况。',
      statusCta: '查看状态监控',
      statusAuthBadge: '需登录',
      keyTitle: 'API Key 用量查询',
      keyDesc: '没有后台账号也能输入 sk- 密钥直接查询总额度、剩余余额与每日调用明细。',
      keyCta: '前往查询'
    },
    pricing: {
      kicker: '计费与倍率说明',
      title: '价格口径清晰，默认按基准直算',
      description: '如未额外配置特殊折扣或分时规则，所有请求均按模型基准单价与 1× 默认倍率实时结算。',
      formulaLabel: '通用计费公式',
      formulaResult: '实付费用',
      formulaBase: '模型基准单价',
      formulaRate: '生效倍率',
      defaultBadge: '默认基准 1×',
      groupsTitle: '当前公开分组倍率',
      groupsEmpty: '开启并配置公开分组后，这里会自动同步各分组倍率与模型数量。',
      notesTitle: '站点补充说明',
      viewPlaza: '查看逐模型完整价目表',
      cards: {
        base: {
          title: '基准单价与官方口径对齐',
          desc: '对话模型按每 100 万 Token 分别统计输入与输出，具体以模型广场标注的实付参考价为准。'
        },
        group: {
          title: '分组倍率与个人专属倍率',
          desc: '默认倍率为 1×；若管理员为你分配了专属倍率，则以专属倍率覆盖分组默认倍率。'
        },
        cache: {
          title: '缓存读取成本更低',
          desc: '命中提示词缓存的请求会单独按缓存读取单价计量，长对话和连续改代码更省额度。'
        },
        dynamic: {
          title: '高峰与阶梯规则透明标注',
          desc: '若某个分组启用了高峰时段倍率或长上下文阶梯计价，会在模型广场对应分组和行内明确提示。'
        }
      }
    },
    steps: {
      kicker: '快速开始',
      title: '三步完成接入',
      description: '无需复杂配置，几分钟内就能在终端或客户端里开始调用。',
      items: {
        obtain: {
          title: '获取账号或 API Key',
          desc: '使用管理员分配的账号登录控制台创建密钥，或直接使用管理员发给你的 sk- API Key。'
        },
        configure: {
          title: '填写接口地址与模型名',
          desc: '在客户端将 Base URL 设为本站接口地址，从模型广场一键复制所需模型 ID。'
        },
        monitor: {
          title: '随时查看用量与状态',
          desc: '通过控制台或「Key 查询」页查看消费明细，需要时前往状态监控确认通道状态。'
        }
      }
    },
    faq: {
      kicker: '常见问题',
      title: '使用前可能会关心的问题',
      description: '以下说明适用于默认配置下的账号与单 Key 使用方式。',
      items: {
        q1: '如何获取账号或 API Key？',
        a1: '本站主要面向邀请与熟人使用。你可以向站点管理员申请登录账号，或直接获取一把可立即调用的 API Key；若站点开放了注册入口，也可点击右上角注册。',
        q2: '我只有 API Key，没有登录账号，怎么看余额和用量？',
        a2: '点击顶部导航的「Key 查询」（/key-usage），粘贴你的 API Key 即可免登录查看剩余额度、时间窗口限额以及每日消耗明细，密钥仅用于本次查询。',
        q3: '费用和倍率是怎么计算的？',
        a3: '实付费用 = 模型基准单价 × 生效倍率。未做额外配置时默认按 1× 结算；如果所在分组设置了折扣倍率或你拥有个人专属倍率，会直接按该倍率计算。',
        q4: '支持哪些编程工具和客户端？',
        a4: '只要支持自定义 Base URL 的主流工具均可接入，包括 Claude Code、Codex、Gemini CLI、Cursor、Cline、Cherry Studio 以及 OpenAI / Anthropic 官方 SDK。',
        q5: '为什么模型广场里没看到某个模型或没显示我的专属倍率？',
        a5: '未登录时模型广场仅展示公开分组与其中已启用的模型。如果你拥有专属分组或个人折扣倍率，请先登录账号后再刷新查看。',
        q6: '调用偶发报错或响应变慢怎么排查？',
        a6: '先核对 Base URL、API Key 与模型 ID（建议从模型广场直接复制）是否匹配；如果配置无误，可登录状态监控页查看通道健康状态，或联系管理员确认上游状态。'
      }
    },
    ctaBanner: {
      title: '准备开始使用',
      descAuth: '你已登录账号，可以直接前往控制台管理密钥，或在模型广场挑选模型。',
      descInvite: '已有账号可直接登录控制台；仅持有 API Key 也可以直接浏览模型广场并免登录查询用量。',
      descOpen: '创建账号或直接登录控制台获取 API Key，立即在常用客户端中接入。',
      primaryAuth: '进入控制台',
      primaryInvite: '登录控制台',
      primaryOpen: '立即注册',
      secondaryPlaza: '浏览模型广场',
      secondaryKey: '查询 Key 用量'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'API Key 用量查询',
    subtitle: '输入您的 API Key 以查看实时消费金额与使用状态',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: '查询',
    querying: '查询中...',
    privacyNote: '您的 Key 仅在浏览器本地处理，不会被存储',
    dateRange: '统计范围:',
    dateRangeToday: '今日',
    dateRange7d: '7 天',
    dateRange30d: '30 天',
    dateRange90d: '90 天',
    dateRangeCustom: '自定义',
    apply: '应用',
    used: '已使用',
    detailInfo: '详细信息',
    tokenStats: 'Token 统计',
    dailyDetail: '按日明细',
    modelStats: '模型用量统计',
    // Table headers
    date: '日期',
    model: '模型',
    requests: '请求数',
    inputTokens: '输入 Tokens',
    outputTokens: '输出 Tokens',
    cacheCreationTokens: '缓存创建',
    cacheReadTokens: '缓存读取',
    cacheWriteTokens: '缓存写入',
    totalTokens: '总 Tokens',
    cost: '费用',
    // Status
    quotaMode: 'Key 限额模式',
    walletBalance: '钱包余额',
    // Ring card titles
    totalQuota: '累计额度',
    limit5h: '5 小时限额',
    keyDailyQuota: '每日额度（北京时间 00:00 重置）',
    limitDaily: '日限额',
    limit7d: '7 天限额',
    limitWeekly: '周限额',
    limitMonthly: '月限额',
    // Detail rows
    remainingQuota: '剩余额度',
    expiresAt: '过期时间',
    todayExpires: '(今日到期)',
    daysLeft: '({days} 天)',
    usedQuota: '已用额度',
    resetNow: '即将重置',
    subscriptionType: '订阅类型',
    billingType: '计费方式',
    subscriptionExpires: '订阅到期',
    // Usage stat cells
    todayRequests: '今日请求',
    todayInputTokens: '今日输入',
    todayOutputTokens: '今日输出',
    todayTokens: '今日 Tokens',
    todayCacheCreation: '今日缓存创建',
    todayCacheRead: '今日缓存读取',
    todayCost: '今日费用',
    rpmTpm: 'RPM / TPM',
    totalRequests: '累计请求',
    totalInputTokens: '累计输入',
    totalOutputTokens: '累计输出',
    totalTokensLabel: '累计 Tokens',
    totalCacheCreation: '累计缓存创建',
    totalCacheRead: '累计缓存读取',
    totalCost: '累计费用',
    avgDuration: '平均耗时',
    // Messages
    enterApiKey: '请输入 API Key',
    querySuccess: '查询成功',
    queryFailed: '查询失败',
    queryFailedRetry: '查询失败，请稍后重试',
    noDailyUsage: '暂无按日用量数据',
  },

  // Setup Wizard
  setup: {
    title: 'Sub2API 安装向导',
    description: '配置您的 Sub2API 实例',
    database: {
      title: '数据库配置',
      description: '连接到您的 PostgreSQL 数据库',
      host: '主机',
      port: '端口',
      username: '用户名',
      password: '密码',
      databaseName: '数据库名称',
      sslMode: 'SSL 模式',
      passwordPlaceholder: '密码',
      ssl: {
        disable: '禁用',
        require: '要求',
        verifyCa: '验证 CA',
        verifyFull: '完全验证'
      }
    },
    redis: {
      title: 'Redis 配置',
      description: '连接到您的 Redis 服务器',
      host: '主机',
      port: '端口',
      username: '用户名（可选）',
      password: '密码（可选）',
      database: '数据库',
      usernamePlaceholder: '默认用户留空',
      passwordPlaceholder: '密码',
      enableTls: '启用 TLS',
      enableTlsHint: '连接 Redis 时使用 TLS（公共 CA 证书）'
    },
    admin: {
      title: '管理员账户',
      description: '创建您的管理员账户',
      email: '邮箱',
      password: '密码',
      confirmPassword: '确认密码',
      passwordPlaceholder: '至少 8 个字符',
      confirmPasswordPlaceholder: '确认密码',
      passwordMismatch: '密码不匹配'
    },
    ready: {
      title: '准备安装',
      description: '检查您的配置并完成安装',
      database: '数据库',
      redis: 'Redis',
      adminEmail: '管理员邮箱'
    },
    status: {
      testing: '测试中...',
      success: '连接成功',
      testConnection: '测试连接',
      installing: '安装中...',
      completeInstallation: '完成安装',
      completed: '安装完成！',
      redirecting: '正在跳转到登录页面...',
      restarting: '服务正在重启，请稍候...',
      timeout: '服务重启时间超出预期，请手动刷新页面。'
    }
  },

  // Common
}
