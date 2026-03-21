import { useEffect, useState } from 'react';
import { EventsOn } from '../wailsjs/runtime/runtime';

function Terminal() {
    const [output, setOutput] = useState('');

    useEffect(() => {
        const off = EventsOn('ssh-output', (data: any) => {
            // data — это string(data) из Go
            setOutput(prev => prev + String(data));
        });

        return () => {
            off(); // отписка при размонтировании
        };
    }, []);

    return (
        <textarea
            value={output}
            readOnly
            style={{ width: '100%', height: '300px', fontFamily: 'monospace' }}
        />
    );
}

export default Terminal;