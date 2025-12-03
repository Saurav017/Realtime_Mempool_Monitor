export default function TxCard({ tx }) {
    return (
      <div className="p-4 bg-gray-800 rounded-lg shadow">
        <p className="text-sm">
          <span className="font-bold">Hash:</span> {tx.hash}
        </p>
        <p className="text-sm">
          <span className="font-bold">From:</span> {tx.from}
        </p>
        <p className="text-sm">
          <span className="font-bold">To:</span>{" "}
          {tx.to ? tx.to : <span className="text-yellow-300">Contract Creation</span>}
        </p>
        <p className="text-sm">
          <span className="font-bold">Gas Price:</span> {tx.gasPrice}
        </p>
      </div>
    );
  }
  