<script lang="ts">
	import type { LucideIcon } from '@lucide/svelte';
	import Activity from '@lucide/svelte/icons/activity';
	import AlertTriangle from '@lucide/svelte/icons/alert-triangle';
	import Archive from '@lucide/svelte/icons/archive';
	import ArrowUpDown from '@lucide/svelte/icons/arrow-up-down';
	import Bell from '@lucide/svelte/icons/bell';
	import Boxes from '@lucide/svelte/icons/boxes';
	import Building2 from '@lucide/svelte/icons/building-2';
	import Check from '@lucide/svelte/icons/check';
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import ChevronLeft from '@lucide/svelte/icons/chevron-left';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import ClipboardList from '@lucide/svelte/icons/clipboard-list';
	import Database from '@lucide/svelte/icons/database';
	import Eye from '@lucide/svelte/icons/eye';
	import EyeOff from '@lucide/svelte/icons/eye-off';
	import Filter from '@lucide/svelte/icons/filter';
	import History from '@lucide/svelte/icons/history';
	import Image from '@lucide/svelte/icons/image';
	import Info from '@lucide/svelte/icons/info';
	import Laptop from '@lucide/svelte/icons/laptop';
	import Layers from '@lucide/svelte/icons/layers';
	import Inbox from '@lucide/svelte/icons/inbox';
	import LayoutDashboard from '@lucide/svelte/icons/layout-dashboard';
	import Loader2 from '@lucide/svelte/icons/loader-2';
	import LogOut from '@lucide/svelte/icons/log-out';
	import Mail from '@lucide/svelte/icons/mail';
	import Megaphone from '@lucide/svelte/icons/megaphone';
	import MessageSquare from '@lucide/svelte/icons/message-square';
	import Menu from '@lucide/svelte/icons/menu';
	import Package from '@lucide/svelte/icons/package';
	import Pencil from '@lucide/svelte/icons/pencil';
	import Plus from '@lucide/svelte/icons/plus';
	import Reply from '@lucide/svelte/icons/reply';
	import Search from '@lucide/svelte/icons/search';
	import Send from '@lucide/svelte/icons/send';
	import Settings from '@lucide/svelte/icons/settings';
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import User from '@lucide/svelte/icons/user';
	import Users from '@lucide/svelte/icons/users';
	import Wrench from '@lucide/svelte/icons/wrench';
	import X from '@lucide/svelte/icons/x';
	import { cn } from '../../design/cn';
	import { ICON_SIZES, type IconName, type IconSize } from './icons';

	/**
	 * Tabla cerrada nombre → componente. Al estar tipada como `Record<IconName, …>`
	 * cualquier icono de la lista blanca sin componente produce un error de
	 * compilación, y cualquier nombre fuera de la lista no es utilizable.
	 */
	const ICONS: Record<IconName, LucideIcon> = {
		'layout-dashboard': LayoutDashboard,
		laptop: Laptop,
		package: Package,
		boxes: Boxes,
		layers: Layers,
		'building-2': Building2,
		users: Users,
		'shield-check': ShieldCheck,
		settings: Settings,
		search: Search,
		menu: Menu,
		x: X,
		plus: Plus,
		pencil: Pencil,
		archive: Archive,
		'clipboard-list': ClipboardList,
		history: History,
		'alert-triangle': AlertTriangle,
		check: Check,
		info: Info,
		'loader-2': Loader2,
		'log-out': LogOut,
		user: User,
		filter: Filter,
		'arrow-up-down': ArrowUpDown,
		'chevron-left': ChevronLeft,
		'chevron-right': ChevronRight,
		'chevron-down': ChevronDown,
		image: Image,
		activity: Activity,
		wrench: Wrench,
		database: Database,
		eye: Eye,
		'eye-off': EyeOff,
		bell: Bell,
		mail: Mail,
		megaphone: Megaphone,
		'message-square': MessageSquare,
		send: Send,
		reply: Reply,
		inbox: Inbox
	};

	let {
		name,
		size = 'md',
		class: className = ''
	}: {
		name: IconName;
		size?: IconSize;
		class?: string;
	} = $props();

	const pixels = $derived(ICON_SIZES[size]);
	/**
	 * En modo runes los componentes son dinámicos: una variable con nombre en
	 * mayúscula puede usarse como etiqueta, sin necesidad de `svelte:component`.
	 */
	const Glyph = $derived(ICONS[name]);
</script>

<Glyph size={pixels} class={cn('shrink-0', className)} aria-hidden="true" focusable="false" />
