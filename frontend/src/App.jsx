import useMempool from "./hooks/useMempool";
import GasChart from "./components/GasChart";
import TPSChart from "./components/TPSChart";
import TxCard from "./components/TxCard";

export default function App() {
  const { txs, gasHistory, tpsHistory } = useMempool();

  return (
    <div className="p-6 bg-gray-900 min-h-screen text-white">
      <h1 className="text-3xl font-bold mb-6">
        ⚡ Realtime Ethereum Mempool Dashboard
      </h1>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <GasChart data={gasHistory} />
        <TPSChart tpsData={tpsHistory} />
      </div>

      <h2 className="text-2xl font-bold mt-6 mb-4">📡 Live Transactions</h2>

      <div className="space-y-4 max-h-[500px] overflow-auto">
        {txs.map((tx, idx) => (
          <TxCard key={idx} tx={tx} />
        ))}
      </div>
    </div>
  );
}
