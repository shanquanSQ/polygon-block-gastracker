import { GasFeeChart } from '@/components/LineChart';
import data from '@/data/84298600_polygon_20260317_062219.json';

export default function Home() {
    return (
        <div className='flex min-h-screen items-center justify-center bg-zinc-50 font-sans dark:bg-black'>
            <main className='flex min-h-screen w-full max-w-5xl flex-col gap-8 py-16 px-8 bg-white dark:bg-black'>
                <div>
                    <h1 className='text-2xl font-semibold tracking-tight text-black dark:text-zinc-50'>
                        Polygon Gas Fee Visualiser
                    </h1>
                    <p className='text-sm text-zinc-500 dark:text-zinc-400 mt-1'>
                        Base fee per gas across sampled blocks
                    </p>
                </div>
                <GasFeeChart data={data} centerBlock='84298600' />
            </main>
        </div>
    );
}
