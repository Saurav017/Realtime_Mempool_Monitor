import { useEffect, useState } from "react";

export default function useMempool() {
  const [txs, setTxs] = useState([]);
  const [gasHistory, setGasHistory] = useState([]);
  const [tpsHistory, setTpsHistory] = useState([]);

  useEffect(() => {
    let txCountLastSecond = 0;

    const ws = new WebSocket("ws://localhost:8090/ws");

    ws.onmessage = (event) => {
      const tx = JSON.parse(event.data);

      // Add to list
      setTxs((prev) => [tx, ...prev].slice(0, 50));

      // Add gas price
      if (tx.gasPrice) {
        const gwei = Number(tx.gasPrice) / 1e9;
        setGasHistory((p) => [...p.slice(-30), gwei]);
      }

      // Track TPS
      txCountLastSecond += 1;
    };

    // Update TPS every second
    const interval = setInterval(() => {
      setTpsHistory((p) => [...p.slice(-30), txCountLastSecond]);
      txCountLastSecond = 0;
    }, 1000);

    return () => {
      ws.close();
      clearInterval(interval);
    };
  }, []);

  return { txs, gasHistory, tpsHistory };
}
