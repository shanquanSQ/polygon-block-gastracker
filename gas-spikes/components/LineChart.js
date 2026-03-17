'use client';

import {
    CartesianGrid,
    Line,
    LineChart,
    XAxis,
    YAxis,
    ReferenceLine,
} from 'recharts';

import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from '@/components/ui/card';
import {
    ChartContainer,
    ChartTooltip,
    ChartTooltipContent,
} from '@/components/ui/chart';

const chartConfig = {
    baseFee: {
        label: 'Base Fee (Gwei)',
        color: 'var(--chart-1)',
    },
};

export function GasFeeChart({ data, centerBlock }) {
    const chartData = data.map((d) => ({
        block: d.block_height,
        baseFee: parseFloat(d.base_fee_per_gas) * 1e9, // convert POL to Gwei
        timestamp: d.timestamp,
    }));

    const centerBlock_ = String(centerBlock);

    return (
        <Card>
            <CardHeader>
                <CardTitle>Base Fee Per Gas</CardTitle>
                <CardDescription>
                    ±300 blocks around block {centerBlock} (interval: 15)
                </CardDescription>
            </CardHeader>
            <CardContent>
                <ChartContainer
                    config={chartConfig}
                    className='h-[400px] w-full'
                >
                    <LineChart
                        accessibilityLayer
                        data={chartData}
                        margin={{ left: 12, right: 12, top: 8, bottom: 8 }}
                    >
                        <CartesianGrid vertical={false} />
                        <XAxis
                            dataKey='block'
                            tickLine={false}
                            axisLine={false}
                            tickMargin={8}
                            tickFormatter={(value) => value.slice(-5)}
                            interval='preserveStartEnd'
                        />
                        <YAxis
                            tickLine={false}
                            axisLine={false}
                            tickMargin={8}
                            tickFormatter={(value) => `${value.toFixed(4)}`}
                            label={{
                                value: 'Gwei',
                                angle: -90,
                                position: 'insideLeft',
                                offset: -2,
                            }}
                        />
                        <ChartTooltip
                            content={({ active, payload }) => {
                                if (!active || !payload?.length) return null;
                                const d = payload[0].payload;
                                return (
                                    <div className='rounded-lg border bg-background p-3 shadow-sm text-sm'>
                                        <p className='font-semibold'>
                                            Block {d.block}
                                        </p>
                                        <p className='text-muted-foreground'>
                                            {d.timestamp}
                                        </p>
                                        <p className='text-[var(--chart-1)]'>
                                            {d.baseFee.toFixed(6)} Gwei
                                        </p>
                                    </div>
                                );
                            }}
                        />
                        <ReferenceLine
                            x={centerBlock_}
                            stroke='var(--chart-2)'
                            strokeDasharray='4 4'
                            label={{
                                value: 'Target',
                                position: 'top',
                                fontSize: 12,
                            }}
                        />
                        <Line
                            dataKey='baseFee'
                            type='monotone'
                            stroke='var(--color-baseFee)'
                            strokeWidth={2}
                            dot={{ fill: 'var(--color-baseFee)', r: 3 }}
                            activeDot={{
                                r: 6,
                                fill: 'red',
                                cursor: 'pointer',
                                onClick: (_, payload) => {
                                    window.open(
                                        `https://polygonscan.com/block/${payload.payload.block}`,
                                        '_blank',
                                        'noopener,noreferrer',
                                    );
                                },
                            }}
                        />
                    </LineChart>
                </ChartContainer>
            </CardContent>
        </Card>
    );
}
