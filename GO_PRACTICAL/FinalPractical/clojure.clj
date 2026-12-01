
(ns java-interoperability)

(defn -main []
  (println "Absolute value:" (Math/abs -42))
  (println "Power:" (Math/pow 2 10))

  (let [arr (java.util.ArrayList.)]
    (.add arr "Go")
    (.add arr "Clojure")
    (.add arr "Java")

    (println "ArrayList size:" (.size arr))
    (println "First element:" (.get arr 0))

    (prn (vec arr)))

  (let [mp (java.util.HashMap.)]
    (.put mp "id" 101)
    (println "HashMap value:" (.get mp "id"))))

(-main)
