import { Line } from "react-chartjs-2";
import { useRef } from "react";
import {
  Chart as ChartJS,
  LineElement,
  CategoryScale,
  LinearScale,
  PointElement,
} from "chart.js";

ChartJS.register(LineElement, CategoryScale, LinearScale, PointElement);

export default function TPSChart({ tpsData }) {
  const chartData = {
    labels: tpsData.map((_, i) => i),
    datasets: [
      {
        label: "TX Per Second",
        data: tpsData,
        borderColor: "#ff00c8",
        backgroundColor: "rgba(255, 0, 200, 0.2)",
      },
    ],
  };

  return (
    <div className="bg-gray-800 p-4 rounded-lg shadow mb-6">
      <h2 className="text-xl font-bold mb-3">⚡ TX Per Second</h2>
      <Line data={chartData} />
    </div>
  );
}
