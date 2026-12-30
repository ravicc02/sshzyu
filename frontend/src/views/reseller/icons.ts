import { h } from 'vue'
import Icon from '@/components/icons/Icon.vue'

const make = (name: 'dollar' | 'chart' | 'users' | 'gift' | 'checkCircle' | 'ban' | 'creditCard' | 'trendingUp') =>
  ({ render: () => h(Icon, { name }) })
export const DollarIcon = make('dollar')
export const ChartIcon = make('chart')
export const UsersIcon = make('users')
export const TicketIcon = make('gift')
export const CheckIcon = make('checkCircle')
export const BanIcon = make('ban')
export const CardIcon = make('creditCard')
export const TrendIcon = make('trendingUp')
