interface Theme {
	value: string;
}

export const theme = $state<Theme>({
	value: 'system'
});
