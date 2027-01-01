/**
 * Tipos compartidos por las primitivas de visualización del sistema.
 *
 * Los gráficos propios (SVG/CSS, sin librería externa) consumen estos datos ya
 * normalizados y colorean cada serie con los tokens semánticos del diseño
 * (`--primary`, `--success`, `--warning`, `--danger`, `--info`). Así el color
 * de un gráfico y el de su insignia de estado nunca se contradicen.
 */
export type ChartTone = 'primary' | 'success' | 'warning' | 'danger' | 'info';

export interface ChartDatum {
	key: string;
	label: string;
	value: number;
	detail?: string;
	tone?: ChartTone;
}
