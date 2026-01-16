<!DOCTYPE html>
<html>
<head>
    <title>Got Best Move</title>
    <style>
        body { font-family: Arial; max-width: 700px; margin: auto; padding: 20px; }
        textarea { width: 100%; height: 100px; }
        #results { margin-top: 20px; }
    </style>
</head>
<body>
    <h1>Got Best Move</h1>

    <p>Paste your PGN or a single FEN:</p>
    <textarea id="inputPGN"></textarea>
    <button onclick="analyze()">Analyze</button>

    <div id="results"></div>

    <script src="stockfish.js"></script>
    <script>
        async function analyze() {
            const input = document.getElementById("inputPGN").value.trim();
            const resultsDiv = document.getElementById("results");
            resultsDiv.innerText = "Analyzing…";

            const engine = STOCKFISH();  
            engine.postMessage("uci");

            // If user inputs FEN directly
            if (/^[rnbqkpRNBQKP1-8]+\/.*$/.test(input)) {
                engine.postMessage("position fen " + input);
            } else {
                engine.postMessage("position startpos moves " + input);
            }

            engine.postMessage("go depth 15");

            engine.onmessage = function(event) {
                if (event.data.includes("bestmove")) {
                    resultsDiv.innerText = "Result: " + event.data;
                }
            };
        }
    </script>
</body>
</html>
