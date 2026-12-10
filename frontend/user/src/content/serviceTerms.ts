// Published purchase terms. Keep translations aligned when changing the agreement.
export const SERVICE_TERMS_VERSION = '2026-11-25'

const zh = [
  ['适用范围', '本协议适用于雪糕AI网站提供的数字商品、账号成品、订阅充值及相关服务。'],
  ['一、服务地区与购买资格', '本服务不适用于中国大陆，不向位于中国大陆的用户销售、交付或提供服务，仅面向身处中国大陆以外地区的海外华人用户。', '购买前，您应确认自己实际位于服务支持地区，且购买、付款及使用本服务符合您所在地适用的法律和第三方平台规则。', '您不得通过虚报所在地、提供虚假资料或其他方式规避服务地区限制。使用代理或 VPN 不会改变您的实际所在地，也不会自动使您具备购买资格。', '提交订单即表示您主动声明上述信息真实。该声明不构成对您身份或所在地事实的替代认定。我们发现订单不符合服务地区要求时，可暂停或拒绝尚未履行的服务，并依法依约处理未履行部分的款项。'],
  ['二、商品信息与第三方关系', '商品类型、价格、数量、订阅周期、交付方式、适用账号、使用条件及售后范围，以购买时商品页面和订单确认内容为准。存在疑问时，请先联系客服确认。', '除非商品页面明确说明并具有相应依据，雪糕AI不代表其与 OpenAI、Anthropic、支付宝或其他第三方存在官方授权、合作或隶属关系。相关名称及标识用于识别商品、服务或付款方式。', '第三方平台可能调整功能、额度、价格、地区政策及使用规则。我们不承诺第三方服务永久可用，也不保证具体模型、功能或额度持续不变；涉及已购服务权益的，按适用法律及订单约定处理。'],
  ['三、账号及使用责任', '您应确保对提交的账号及资料具有合法使用权限，并保证资料真实、准确。自有账号充值与账号成品属于不同商品，请在付款前确认。', '您不得使用本服务实施欺诈、侵权、洗钱、攻击、违法内容生成或其他违法行为，也不得冒用他人账号、身份或付款工具。', '账号风险可能受到登录地区、网络环境、账号历史、第三方风控及使用行为影响。我们不作“永久免封”“绝不触发验证”等保证。因我们提供的商品存在缺陷或履约过错造成的问题，仍按约定及法律承担相应责任。'],
  ['四、订单、交付与核销', '付款成功不一定代表订阅已经开通。涉及核销的商品，您需按订单说明完成核销并确认办理结果；人工交付商品按商品页面约定的时间及方式交付。', '核销码、账号资料和订单密码属于敏感凭证，请妥善保管，勿向无关人员提供。如发现泄露或异常，请及时联系客服。', '因您提交错误信息、提供无权使用的账号或不符合明确购买条件导致无法办理的，我们将说明原因并协商处理。依法不得转由您承担的责任除外。'],
  ['五、售后与退款', '售后期限、保障内容及限制应在商品页面明确展示。“质保首次登录”等特殊条件须在购买前单独提示，不排除依法享有的权利。', '未交付、无法交付、商品存在缺陷或与约定不符的，可凭订单信息申请处理。根据实际情况及适用法律，采取补交付、修复、换码、重新办理或退还相应款项等措施。', '数字商品交付、核销或开始履行后，是否支持非质量原因退款，按商品性质、购买前明确告知并经您确认的条件及适用法律判断。不以“虚拟商品一律不退”为由排除法定退款权利。', '因本服务原因退款的，不额外收取不合理费用。区块链付款通常不可撤销，退款需核实原订单、币种、网络及地址，不能承诺与原付款相同的法币折算价值。'],
  ['六、付款安全', '请按收银台展示的订单金额、币种、网络、地址及有效期付款。付款前核对信息，勿向客服私下提供的未经验证地址转账。', '错链、错币、少付、多付或超时付款可能需要人工核查，能否找回取决于实际情况。因收银台错误、系统故障或我们的过错造成的损失，不适用转嫁给用户的免责约定。'],
  ['七、个人信息与资料保护', '我们仅在处理订单、交付、核销、售后及履行法定义务所必需的范围内处理您的资料，具体规则见隐私政策。', '涉及向办理服务的合作方提供账号资料、跨境传输或其他需要特别告知、同意的处理活动，应另行明确说明，不能仅以本协议概括授权。', '请勿提交无关的身份证件、支付密码或其他非必要敏感资料。'],
  ['八、服务中断与责任边界', '因第三方平台故障、网络中断、政策变化或不可抗力导致服务异常时，我们将及时告知并采取合理补救措施，按实际履行情况处理订单。', '在法律允许范围内，不对缺乏合理预见性、因果关系或充分证据的间接损失作出赔偿承诺。', '本协议不排除或限制依法不得排除、限制的责任，包括适用法律规定的人身损害责任，以及因故意或重大过失造成损失应承担的责任。'],
  ['九、协议变更与争议处理', '协议更新不追溯减少已成立订单的既有权益。重大变更应以显著方式提示；依法需要重新同意的，另行取得同意。', '争议可先通过客服协商解决。争议的适用法律和管辖依相关法律确定，不排除消费者依法享有的强制性保护。', '本协议部分条款无效，不影响其他合法有效条款的效力。'],
]

const en = [
  ['Scope', 'These terms apply to digital goods, prepared accounts, subscription top-ups and related services offered by XUEGAOAI.'],
  ['1. Service regions and eligibility', 'This service is not available in mainland China. We do not sell, deliver or provide services to users located in mainland China. Services are intended only for overseas Chinese users physically outside mainland China.', 'Before purchasing, confirm that you are in a supported region and that purchasing, paying for and using the service complies with local law and third-party platform rules.', 'Do not misrepresent your location or provide false information to bypass regional restrictions. A proxy or VPN does not change your physical location or automatically make you eligible.', 'Submitting an order is your declaration that this information is true, not conclusive proof of identity or location. Ineligible unfulfilled orders may be suspended or refused, with unfulfilled payments handled under applicable law and the order terms.'],
  ['2. Products and third parties', 'Product type, price, quantity, subscription period, delivery, eligible accounts, usage conditions and support coverage are those shown on the product page and confirmed order. Contact support before paying if uncertain.', 'Unless expressly stated and substantiated, XUEGAOAI does not claim official authorization, partnership or affiliation with OpenAI, Anthropic, Alipay or other third parties. Names and marks identify products, services and payment methods.', 'Third parties may change features, limits, prices, regional policies and rules. Permanent availability or unchanged models, features and limits are not guaranteed. Purchased rights are handled under applicable law and the order terms.'],
  ['3. Accounts and permitted use', 'You must have lawful permission to use submitted accounts and information and ensure their accuracy. Top-ups for your own account and prepared accounts are different products; confirm before paying.', 'Do not use the service for fraud, infringement, money laundering, attacks, unlawful content or other illegal activities, or misuse another person’s identity, account or payment method.', 'Account risks depend on location, network, history, platform controls and usage. No permanent immunity from bans or verification is promised. We remain responsible for defects and our own failure to perform as required by law and the agreement.'],
  ['4. Orders, delivery and redemption', 'Payment does not necessarily mean a subscription is active. Complete required redemption steps and verify the outcome. Manual delivery follows the product’s stated schedule and method.', 'Protect redemption codes, account information and order passwords. Do not share them unnecessarily; contact support promptly if compromised.', 'If inaccurate information, unauthorized accounts or failure to meet disclosed purchase conditions prevents fulfillment, we will explain and seek a resolution. Responsibilities that cannot legally be transferred to you remain unaffected.'],
  ['5. Support and refunds', 'Support periods, coverage and limits must be stated on the product page. Special terms such as a first-login warranty must be highlighted before purchase and do not exclude statutory rights.', 'For missing, impossible, defective or nonconforming delivery, request assistance with your order information. Remedies may include delivery, repair, replacement codes, reprocessing or an appropriate refund under applicable law.', 'After digital delivery, redemption or performance begins, non-defect refunds depend on product nature, conditions clearly disclosed and accepted before purchase, and applicable law. Digital status alone does not remove statutory refund rights.', 'No unreasonable extra fees apply to refunds caused by our service. Blockchain payments are generally irreversible. Refunds require verification of the order, currency, network and address; the original fiat-equivalent value is not guaranteed.'],
  ['6. Payment security', 'Check the checkout amount, currency, network, address and deadline before paying. Do not transfer to unverified addresses privately supplied by someone claiming to be support.', 'Wrong-network, wrong-currency, short, excess or late payments may require investigation; recovery depends on circumstances. Losses caused by checkout errors, system failures or our fault are not shifted to users by a disclaimer.'],
  ['7. Personal information', 'We process information only as necessary for orders, delivery, redemption, support and legal duties. See the Privacy Policy.', 'Account disclosures to service partners, cross-border transfers and other processing requiring specific notice or consent must be separately explained. These terms are not blanket authorization.', 'Do not submit unrelated identity documents, payment passwords or unnecessary sensitive information.'],
  ['8. Interruptions and liability', 'For third-party failures, outages, policy changes or force majeure, we will notify users and take reasonable remedial steps, handling orders according to actual performance.', 'To the extent permitted by law, we make no compensation promise for indirect losses lacking reasonable foreseeability, causation or sufficient evidence.', 'Nothing excludes or limits liability that cannot legally be excluded or limited, including applicable personal-injury liability and losses caused by intentional misconduct or gross negligence.'],
  ['9. Changes and disputes', 'Updates do not retrospectively reduce established order rights. Material changes will be highlighted and renewed consent obtained where legally required.', 'Contact support first to seek resolution. Applicable law and jurisdiction are determined under relevant law, without excluding mandatory consumer protections.', 'Invalidity of a provision does not invalidate other lawful provisions.'],
]

const traditionalPairs = '国國 陆陸 适適 务務 销銷 户戶 仅僅 华華 购購 应應 实實 际際 区區 并並 规規 与與 权權 资資 认認 个個 账帳 订訂 价價 数數 额額 关關 联聯 标標 识識 调調 变變 续續 处處 责責 确確 诈詐 钱錢 击擊 违違 为為 风風 险險 录錄 环環 历歷 触觸 验驗 错錯 问問 题題 单單 码碼 请請 发發 现現 时時 将將 说說 协協 后後 质質 损損 换換 还還 链鏈 币幣 络絡 转轉 隐隱 护護 据據 断斷 异異 补補 偿償 间間 证證 边邊 义義 议議 争爭 辖轄 减減 显顯 响響 无無 条條 览覽 传傳 递遞 终終 诺諾 长長 备備 开開 启啟 经經 营營 范範 围圍 周週 询詢 础礎 线線 别別 尽盡 许許 让讓 从從 误誤 拟擬 导導 视視 过過 罚罰 书書 报報 泄洩 预預 见見 赔賠 凭憑 复複 杂雜 网網 获獲 约約 写寫 载載 征徵 余餘 语語 简簡 体體 当當 则則 审審 准準 兑兌 称稱 号號 拥擁 带帶 稳穩 沟溝 达達 页頁 邮郵 劳勞 动動 种種 扫掃 划劃 齐齊 够夠 卖賣 负負 势勢 构構 买買 详詳 细細 费費 担擔 扩擴 强強 释釋 记記 储儲 册冊 删刪 暂暫 绝絕 办辦 输輸'.split(' ')
const traditionalCharacters = Object.fromEntries(traditionalPairs.map(pair => [pair[0], pair[1]]))
const traditional = zh.map(section => section.map(text => Array.from(text, character => traditionalCharacters[character] || character).join('')))

function applyBrandName(sections: string[][], siteName?: string): string[][] {
  const brand = String(siteName || '').trim()
  if (!brand) return sections
  return sections.map(section => section.map(text => text.replace(/雪糕\s*AI/g, brand).replace(/XUEGAOAI/g, brand)))
}

export function serviceTerms(locale: string, siteName?: string): string[][] {
  const base = locale === 'en-US' ? en : locale === 'zh-TW' ? traditional : zh
  return applyBrandName(base, siteName)
}

const privacyZh = [
 ['适用范围', '本政策说明雪糕AI在注册、登录、下单、付款、交付、核销和售后过程中如何处理个人信息。'],
 ['处理的信息', '根据您实际使用的功能，我们可能处理联系邮箱、账号及登录验证资料、订单及交付记录、付款渠道和交易标识、您主动提交的售后资料，以及保障安全所需的网络地址和访问日志。游客订单密码用于查单验证，请勿与其他网站的密码重复。', '涉及账号办理资料时，仅应提交对应服务明确要求的必要信息；不要在聊天或无关表单中提交支付密码、钱包私钥或助记词。'],
 ['用途与必要共享', '相关信息用于身份及订单验证、金额核对、付款确认、交付、核销、售后处理、防范滥用和履行法定义务。', '完成服务可能需要使用支付、托管、邮件或办理服务的合作方。涉及提供账号资料、跨境传输或依法需要特别同意的处理，应另行告知处理目的、资料范围及必要事项，并按适用法律取得同意。我们不以本政策作为无限制共享的授权。'],
 ['浏览器存储与安全', '网站可能使用 Cookie、浏览器本地存储或会话存储保存登录状态、购物选择、页面偏好及必要的查单状态。不要在公共设备保存登录或订单凭证；使用后应退出并清理相关存储。', '请妥善保护邮箱、订单密码和核销码。互联网传输及第三方系统无法保证绝对安全；发生异常时请及时联系客服。'],
 ['保存与您的权利', '信息仅在提供服务、处理争议及履行适用法律义务所必需的期间保存。超出必要范围的信息应按适用法律删除或匿名化处理。', '您可通过站内客服申请访问、更正、删除相关资料，或提出撤回同意、账户处理等请求。为保护账号及订单安全，处理请求前可能需要核实身份；依法必须保留的交易资料不因撤回同意立即删除。'],
 ['第三方及政策更新', '第三方支付、登录或核销服务有其自己的信息处理规则。访问前请查看相应说明。', '如本政策有重大变更，将以显著方式提示；依法需要重新同意的，另行取得同意。'],
]
const privacyEn = [
 ['Scope', 'This policy explains personal-information processing for registration, login, orders, payment, delivery, redemption and support at XUEGAOAI.'],
 ['Information processed', 'Depending on features used, information may include contact email, account and login-verification details, orders and delivery records, payment channels and transaction identifiers, support information you submit, and network addresses and access logs needed for security. Guest order passwords verify order access; do not reuse other passwords.', 'Submit account-processing information only when specifically required for the service. Never submit payment passwords, wallet private keys or seed phrases in chat or unrelated forms.'],
 ['Purposes and necessary sharing', 'Information is used for identity and order verification, pricing and payment confirmation, delivery, redemption, support, abuse prevention and legal duties.', 'Payment, hosting, email or fulfillment partners may be needed. Account disclosure, cross-border transfers and processing requiring specific consent must be separately explained, including purpose and information scope, with consent obtained under applicable law. This policy is not unrestricted sharing authorization.'],
 ['Browser storage and security', 'Cookies, local storage or session storage may retain login state, purchase selections, preferences and necessary order-access state. Avoid saving credentials on public devices; sign out and clear relevant storage afterward.', 'Protect your email, order passwords and redemption codes. Absolute security of internet transmission and third-party systems cannot be guaranteed. Contact support promptly about suspicious activity.'],
 ['Retention and your rights', 'Information is retained only as needed for service, disputes and applicable legal obligations. Unnecessary information should be deleted or anonymized under applicable law.', 'Contact site support to request access, correction, deletion, withdrawal of consent or account-related action. Identity verification may be required for security. Legally required transaction records are not immediately deleted when consent is withdrawn.'],
 ['Third parties and updates', 'Third-party payment, login and redemption services have their own processing rules. Review their notices before use.', 'Material policy changes will be highlighted and fresh consent obtained when required by law.'],
]
export function privacyPolicy(locale: string, siteName?: string): string[][] {
  let base = privacyZh
  if (locale === 'en-US') base = privacyEn
  else if (locale === 'zh-TW') base = privacyZh.map(section => section.map(text => Array.from(text, c => traditionalCharacters[c] || c).join('')))
  return applyBrandName(base, siteName)
}
